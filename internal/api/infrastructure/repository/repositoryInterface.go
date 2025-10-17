package repository

import (
	"voice/reader/internal/model"

	"github.com/google/uuid"
)

type IRepository interface {
	FindByFileIDAndIndex(fileID uuid.UUID, index uint) (*model.Chunk, error)
}
