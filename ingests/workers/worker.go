package workers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"sync"
	"time"

	"ingests/models"
	"ingests/parsers"

	"github.com/lib/pq"
)

type WorkerPool struct {
	db          *sql.DB
	eventChan   <-chan models.IngestEvent
	workerCount int
	batchSize   int
	flushTime   time.Duration
	parserMap   map[string]parsers.LogParser
}

func NewWorkerPool(db *sql.DB, eventChan <-chan models.IngestEvent, workerCount, batchSize int, flushTime time.Duration) *WorkerPool {
	return &WorkerPool{
		db:          db,
		eventChan:   eventChan,
		workerCount: workerCount,
		batchSize:   batchSize,
		flushTime:   flushTime,
		parserMap: map[string]parsers.LogParser{
			"aws_cloudtrail": parsers.NewAWSCloudTrailParser(),
			"microsoft365":   parsers.NewM365Parser(),
			"crowdstrike":    parsers.NewCrowdStrikeParser(),
			"windows":        parsers.NewWindowsParser(),
			"syslog":         parsers.NewSyslogParser(),
			"http_api":       parsers.NewHTTPAPIParser(),
		},
	}
}

func (wp *WorkerPool) Start(ctx context.Context, wg *sync.WaitGroup) {
	for i := 0; i < wp.workerCount; i++ {
		wg.Add(1)
		go wp.worker(ctx, wg, i)
	}
	log.Printf("[Worker Pool] Started %d workers (BatchSize: %d, Flush: %v)", wp.workerCount, wp.batchSize, wp.flushTime)
}

func (wp *WorkerPool) worker(ctx context.Context, wg *sync.WaitGroup, id int) {
	defer wg.Done()

	batch := make([]*models.NormalizedLog, 0, wp.batchSize)
	ticker := time.NewTicker(wp.flushTime)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Graceful shutdown: flush remaining events before exiting
			if len(batch) > 0 {
				wp.insertBatch(batch)
			}
			log.Printf("[Worker-%d] Exiting cleanly.", id)
			return

		case event, ok := <-wp.eventChan:
			if !ok {
				if len(batch) > 0 {
					wp.insertBatch(batch)
				}
				return
			}

			//Select Parser
			parser, exists := wp.parserMap[event.Source]
			if !exists {
				// Fallback to HTTP API parser if unknown, or discard.
				parser = wp.parserMap["http_api"]
			}

			//Parse Event
			normalized, err := parser.Parse(event.Payload)
			if err != nil {
				log.Printf("[Worker-%d] Parse error for source %s: %v", id, event.Source, err)
				normalized = &models.NormalizedLog{
					Timestamp: time.Now(),
					Source:    event.Source,
					Action:    "error",
					Severity:  10,
					Raw:       string(event.Payload),
				}
			}

			// Inject TenantID safely
			normalized.Tenant = event.TenantID

			//Add to Batch
			batch = append(batch, normalized)

			//Flush if full
			if len(batch) >= wp.batchSize {
				wp.insertBatch(batch)
				// Clear batch safely without reallocating
				batch = batch[:0]
			}

		case <-ticker.C:
			// Flush periodically even if batch is not full
			if len(batch) > 0 {
				wp.insertBatch(batch)
				batch = batch[:0]
			}
		}
	}
}

// insertBatch performs a high-performance bulk insert into PostgreSQL using pq.CopyIn
// Alternatively, standard bulk insert phrasing can be used.
func (wp *WorkerPool) insertBatch(logs []*models.NormalizedLog) {
	if len(logs) == 0 {
		return
	}

	tx, err := wp.db.Begin()
	if err != nil {
		log.Printf("[Worker DB] Failed to begin tx: %v", err)
		return
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(pq.CopyIn("logs", "timestamp", "tenant_id", "source", "event_type", "severity", "action", "attributes", "raw_log"))
	if err != nil {
		log.Printf("[Worker DB] Prepare CopyIn error: %v", err)
		return
	}
	defer stmt.Close()

	for _, l := range logs {
		// Serialize dynamically added cloud or host fields to JSONB
		attrs := make(map[string]interface{})
		if l.Vendor != "" {
			attrs["vendor"] = l.Vendor
		}
		if l.Product != "" {
			attrs["product"] = l.Product
		}
		if l.SourceIP != "" {
			attrs["src_ip"] = l.SourceIP
		}
		if l.User != "" {
			attrs["user"] = l.User
		}
		if l.CloudAccount != "" {
			attrs["cloud.account_id"] = l.CloudAccount
		}
		if l.CloudRegion != "" {
			attrs["cloud.region"] = l.CloudRegion
		}
		if l.CloudService != "" {
			attrs["cloud.service"] = l.CloudService
		}

		attrJSON, _ := json.Marshal(attrs)

		// Ensure EventType is not empty (NOT NULL column)
		eventType := l.EventType
		if eventType == "" {
			eventType = "unknown"
		}

		// Cast attrJSON to string — pq.CopyIn requires text for JSONB columns, not []byte
		_, err = stmt.Exec(l.Timestamp, l.Tenant, l.Source, eventType, l.Severity, l.Action, string(attrJSON), l.Raw)
		if err != nil {
			log.Printf("[Worker DB] CopyIn Exec error (skipping row): %v", err)
			continue
		}
	}

	// Flush the copy
	_, err = stmt.Exec()
	if err != nil {
		log.Printf("[Worker DB] CopyIn Flush error: %v", err)
		return
	}

	err = tx.Commit()
	if err != nil {
		log.Printf("[Worker DB] Transaction Commit error: %v", err)
	} else {
		log.Printf("[Worker DB] Successfully inserted %d logs", len(logs))
	}
}
