package parsers

import (
	"encoding/json"
	"fmt"
	"time"

	"ingests/models"
)

type awsUserIdentity struct {
	Type     string `json:"type"`
	UserName string `json:"userName"`
	ARN      string `json:"arn"`
}

type awsCloudTrailLog struct {
	EventTime          string          `json:"eventTime"`
	EventName          string          `json:"eventName"`
	SourceIPAddress    string          `json:"sourceIPAddress"`
	UserIdentity       awsUserIdentity `json:"userIdentity"`
	AWSRegion          string          `json:"awsRegion"`
	RecipientAccountID string          `json:"recipientAccountId"`
	ErrorCode          string          `json:"errorCode"`
	ErrorMessage       string          `json:"errorMessage"`

	// (ConsoleLogin → {"ConsoleLogin":"Failure"}, TerminateInstances → {"instancesSet":{...}})
	ResponseElements json.RawMessage `json:"responseElements"`
}

type AWSCloudTrailParser struct{}

func NewAWSCloudTrailParser() LogParser {
	return &AWSCloudTrailParser{}
}

func (p *AWSCloudTrailParser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {
	var raw awsCloudTrailLog

	// Unmarshal ลง Typed Struct โดยตรง — Go skip unknown keys อัตโนมัติ
	// ป้องกัน memory bloat ถ้า attacker ส่ง JSON ที่มี keys จำนวนมาก
	if err := json.Unmarshal(rawPayload, &raw); err != nil {
		return nil, fmt.Errorf("aws_cloudtrail: invalid JSON payload: %w", err)
	}

	parsedTime, err := time.Parse(time.RFC3339, raw.EventTime)
	if err != nil {
		parsedTime, err = time.Parse("2006-01-02T15:04:05Z", raw.EventTime)
		if err != nil {
			parsedTime = time.Now()
		}
	}

	normalized := &models.NormalizedLog{
		Timestamp:    parsedTime,
		Source:       "aws_cloudtrail",
		Vendor:       "AWS",
		Product:      "CloudTrail",
		EventType:    raw.EventName,
		SourceIP:     raw.SourceIPAddress,
		User:         raw.UserIdentity.UserName,
		CloudAccount: raw.RecipientAccountID,
		CloudRegion:  raw.AWSRegion,
		CloudService: "CloudTrail",
		Raw:          string(rawPayload),
	}

	// Default: audit event ปกติ — ความรุนแรงต่ำ
	normalized.Severity = 2
	normalized.Action = "success"

	// Case 1: มี errorCode → API call ล้มเหลว
	if raw.ErrorCode != "" {
		normalized.Severity = 6
		normalized.Action = "error"
		normalized.EventType = fmt.Sprintf("%s (%s)", raw.EventName, raw.ErrorCode)
		return normalized, nil
	}

	// Case 2: ตรวจสอบ responseElements โดยใช้ json.RawMessage แบบ targeted
	// แทนที่จะ unmarshal ทั้ง object ให้ unmarshal เฉพาะ key ที่ต้องการ
	// ตัวอย่าง: {"ConsoleLogin":"Failure"} หรือ {"ConsoleLogin":"Success"}
	if len(raw.ResponseElements) > 0 {
		var responseMap map[string]json.RawMessage
		if err := json.Unmarshal(raw.ResponseElements, &responseMap); err == nil {
			if statusRaw, found := responseMap[raw.EventName]; found {
				var status string
				if err := json.Unmarshal(statusRaw, &status); err == nil && status == "Failure" {
					normalized.Severity = 8
					normalized.Action = "failure"
				}
			}
		}
	}

	// Case 3: Destructive / High-impact events ที่ต้องเฝ้าระวังเสมอ
	switch raw.EventName {
	case "DeleteUser", "DeleteBucket", "PutBucketPolicy", "CreateAccessKey":
		if normalized.Severity < 7 {
			normalized.Severity = 7
			normalized.Action = "alert"
		}
	}

	return normalized, nil
}
