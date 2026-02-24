package services

import (
	"context"
	"log"
	"log-backend/models"
	"log-backend/repository"
	"math"
)

type LogService interface {
	GetDashboardData(ctx context.Context, tenantID string) (models.DashboardResponse, error)
	ExploreLogs(ctx context.Context, req models.SearchLogRequest) (models.PaginatedLogResponse, error)
}

type logService struct {
	repo repository.LogRepository
}

func NewLogService(repo repository.LogRepository) LogService {
	return &logService{repo: repo}
}

func (s *logService) GetDashboardData(ctx context.Context, tenantID string) (models.DashboardResponse, error) {

	topIPs, err := s.repo.GetTopField(ctx, tenantID, "src_ip", 5)
	if err != nil {
		log.Printf("Warning: failed to get top IPs for tenant %s: %v", tenantID, err)
	}

	topEvents, err := s.repo.GetTopField(ctx, tenantID, "event_type", 5)
	if err != nil {
		log.Printf("Warning: failed to get top events for tenant %s: %v", tenantID, err)
	}

	timeline, err := s.repo.GetTimeline(ctx, tenantID, "hour")
	if err != nil {
		log.Printf("Warning: failed to get timeline for tenant %s: %v", tenantID, err)
	}

	return models.DashboardResponse{
		TopIPs:    topIPs,
		TopEvents: topEvents,
		Timeline:  timeline,
	}, nil
}

func (s *logService) ExploreLogs(ctx context.Context, req models.SearchLogRequest) (models.PaginatedLogResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 50
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	logs, total, err := s.repo.SearchLogs(ctx, req)
	if err != nil {
		return models.PaginatedLogResponse{}, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))

	return models.PaginatedLogResponse{
		Data:       logs,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}
