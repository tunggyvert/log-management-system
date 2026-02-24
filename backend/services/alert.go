package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"log-backend/models"
	"log-backend/repository"
)

type AlertService interface {
	GetAlerts(tenantID string) ([]models.Alert, error)
	MarkAsRead(alertID, tenantID string) error
	StartAlertWorker(ctx context.Context, tenants []string)
	// Notification settings
	GetNotificationRules(tenantID string) ([]models.AlertRule, error)
	CreateNotificationRule(tenantID, channel, config string) error
}

type alertService struct {
	alertRepo repository.AlertRepository
	notifier  *Notifier
}

func NewAlertService(alertRepo repository.AlertRepository, notifier *Notifier) AlertService {
	return &alertService{
		alertRepo: alertRepo,
		notifier:  notifier,
	}
}

func (s *alertService) GetAlerts(tenantID string) ([]models.Alert, error) {
	return s.alertRepo.GetAlerts(tenantID)
}

func (s *alertService) MarkAsRead(alertID, tenantID string) error {
	return s.alertRepo.MarkAsRead(alertID, tenantID)
}

func (s *alertService) GetNotificationRules(tenantID string) ([]models.AlertRule, error) {
	return s.notifier.ruleRepo.GetAllRules(tenantID)
}

func (s *alertService) CreateNotificationRule(tenantID, channel, config string) error {
	return s.notifier.ruleRepo.CreateRule(tenantID, channel, config)
}

// StartAlertWorker เป็น Background Goroutine ที่สแกน DB ทุก 30 วินาที
func (s *alertService) StartAlertWorker(ctx context.Context, tenants []string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	log.Println("[Alert Worker] Started. Scanning every 30 seconds...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[Alert Worker] Stopping.")
			return
		case <-ticker.C:
			s.runRules(tenants)
		}
	}
}

func (s *alertService) runRules(tenants []string) {
	for _, tenantID := range tenants {
		s.checkLoginFailedBurst(tenantID)
		s.checkAuditLogCleared(tenantID)
		s.checkHighSeverityBurst(tenantID)
	}
}

// fireAlert สร้าง Alert ลง DB + ส่ง Notification ทุกช่องทาง
func (s *alertService) fireAlert(tenantID, alertName string, severity int, msg string) {
	err := s.alertRepo.CreateAlert(tenantID, alertName, severity, msg)
	if err != nil {
		log.Printf("[Alert Worker] Error creating alert: %v", err)
		return
	}
	log.Printf("[Alert Worker] ALERT: %s (Tenant: %s)", msg, tenantID)

	// ส่ง Notification (Email / LINE) แบบ async
	if s.notifier != nil {
		go s.notifier.NotifyAll(tenantID, alertName, severity, msg)
	}
}

func (s *alertService) checkLoginFailedBurst(tenantID string) {
	count, err := s.alertRepo.CountRecentByType(tenantID, "login_failed", 1)
	if err != nil {
		log.Printf("[Alert Worker] Error checking login_failed for tenant %s: %v", tenantID, err)
		return
	}
	if count >= 5 {
		msg := fmt.Sprintf("Detected %d failed login attempts in the last 1 minute", count)
		s.fireAlert(tenantID, "Brute Force Detected", 9, msg)
	}
}

func (s *alertService) checkAuditLogCleared(tenantID string) {
	count, err := s.alertRepo.CountRecentByType(tenantID, "Audit Log Cleared", 5)
	if err != nil {
		log.Printf("[Alert Worker] Error checking Audit Log Cleared: %v", err)
		return
	}
	if count >= 1 {
		msg := "Audit log was cleared — possible evidence tampering"
		s.fireAlert(tenantID, "Audit Log Cleared", 10, msg)
	}
}

func (s *alertService) checkHighSeverityBurst(tenantID string) {
	highSevTypes := []string{"Logon Failed", "UserLoginFailed", "ConsoleLogin"}
	totalHighSev := 0
	for _, evtType := range highSevTypes {
		count, err := s.alertRepo.CountRecentByType(tenantID, evtType, 5)
		if err != nil {
			continue
		}
		totalHighSev += count
	}
	if totalHighSev >= 3 {
		msg := fmt.Sprintf("Detected %d high-severity events in the last 5 minutes", totalHighSev)
		s.fireAlert(tenantID, "High Severity Burst", 8, msg)
	}
}
