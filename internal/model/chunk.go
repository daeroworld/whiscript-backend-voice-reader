package model

import (
	"time"

	"github.com/google/uuid"
)

type Chunk struct {
	FileID    uuid.UUID
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Index     uint
	ChunkData []byte
	CreatedAt time.Time
}
