package services

import (
	"context"
	"log"
	"log-backend/repository"
	"time"
)

type RetentionService struct {
	repo repository.RetentionRepository
}

func NewRetentionService(repo repository.RetentionRepository) *RetentionService {
	return &RetentionService{repo: repo}
}

func (s *RetentionService) StartWorker(ctx context.Context, days int) {
	s.cleanup(ctx, days)
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.cleanup(ctx, days)
		}
	}

}

func (s *RetentionService) cleanup(ctx context.Context, days int) {
	log.Printf("Starting Cleanup for logs order that %d days", days)

	start := time.Now()

	deletedCount, err := s.repo.DropOldPartions(ctx, days)
	if err != nil {
		log.Printf("Failed to delete : %v", err)
		return
	}

	duration := time.Since(start)

	if deletedCount > 0 {
		log.Printf("Successfully deleted %d rows in %v", deletedCount, duration)
	} else {
		log.Printf("No old logs to delete")
	}
}
