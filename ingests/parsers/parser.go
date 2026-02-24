package parsers

import "ingests/models"

type LogParser interface {
	Parse(rawPayload []byte) (*models.NormalizedLog, error)
}
