package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"log-backend/repository"
)

type Notifier struct {
	ruleRepo   repository.AlertRuleRepository
	httpClient *http.Client
}

func NewNotifier(ruleRepo repository.AlertRuleRepository) *Notifier {
	return &Notifier{
		ruleRepo: ruleRepo,
		httpClient: &http.Client{
			Timeout: 5 * time.Second, // ถ้าปลายทางช้า/ล่ม → ไม่ block Rule Engine
		},
	}
}

// NotifyAll ส่งการแจ้งเตือนไปทุกช่องทางที่ Tenant ตั้งค่าไว้
func (n *Notifier) NotifyAll(tenantID, alertName string, severity int, message string) {
	rules, err := n.ruleRepo.GetActiveRules(tenantID)
	if err != nil {
		log.Printf("[Notifier] Error fetching rules for tenant %s: %v", tenantID, err)
		return
	}

	for _, rule := range rules {
		switch rule.Channel {
		case "email":
			go n.sendEmail(rule.Config, alertName, severity, message)
		case "line":
			go n.sendLINE(rule.Config, alertName, severity, message)
		default:
			log.Printf("[Notifier] Unknown channel: %s", rule.Channel)
		}
	}
}

type lineConfig struct {
	Token string `json:"token"`
}

func (n *Notifier) sendLINE(configJSON string, alertName string, severity int, message string) {
	var cfg lineConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		log.Printf("[Notifier LINE] Invalid config: %v", err)
		return
	}

	if cfg.Token == "" {
		log.Printf("[Notifier LINE] Empty token, skipping")
		return
	}

	// LINE Notify API: POST https://notify-api.line.me/api/notify
	body := fmt.Sprintf("\n🚨 Alert: %s\n⚠️ Severity: %d/10\n📝 %s", alertName, severity, message)

	data := url.Values{}
	data.Set("message", body)

	req, err := http.NewRequest("POST", "https://notify-api.line.me/api/notify", strings.NewReader(data.Encode()))
	if err != nil {
		log.Printf("[Notifier LINE] Request error: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+cfg.Token)

	resp, err := n.httpClient.Do(req)
	if err != nil {
		log.Printf("[Notifier LINE] Send error: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		log.Printf("[Notifier LINE] ✅ Sent: %s", alertName)
	} else {
		log.Printf("[Notifier LINE] ❌ Failed (HTTP %d): %s", resp.StatusCode, alertName)
	}
}

type emailConfig struct {
	To       string `json:"to"`
	SMTPHost string `json:"smtp_host"`
	SMTPPort int    `json:"smtp_port"`
	SMTPUser string `json:"smtp_user"`
	SMTPPass string `json:"smtp_pass"`
}

func (n *Notifier) sendEmail(configJSON string, alertName string, severity int, message string) {
	var cfg emailConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		log.Printf("[Notifier Email] Invalid config: %v", err)
		return
	}

	if cfg.To == "" || cfg.SMTPHost == "" {
		log.Printf("[Notifier Email] Missing required fields (to/smtp_host), skipping")
		return
	}

	subject := fmt.Sprintf("🚨 Log Alert: %s (Severity %d/10)", alertName, severity)
	body := fmt.Sprintf("Subject: %s\r\nFrom: %s\r\nTo: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n\r\nSeverity: %d/10\r\nAlert: %s",
		subject, cfg.SMTPUser, cfg.To, message, severity, alertName)

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	var auth smtp.Auth
	if cfg.SMTPUser != "" && cfg.SMTPPass != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}

	err := smtp.SendMail(addr, auth, cfg.SMTPUser, []string{cfg.To}, []byte(body))
	if err != nil {
		log.Printf("[Notifier Email] ❌ Send error to %s: %v", cfg.To, err)
		return
	}

	log.Printf("[Notifier Email] ✅ Sent to %s: %s", cfg.To, alertName)
}
