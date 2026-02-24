package models

import "time"

type TopChart struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type TimelineChart struct {
	Time  time.Time `json:"time"`
	Count int       `json:"count"`
}

type DashboardResponse struct {
	TopIPs    []TopChart      `json:"top_ips"`
	TopEvents []TopChart      `json:"top_events"`
	Timeline  []TimelineChart `json:"timeline"`
}
