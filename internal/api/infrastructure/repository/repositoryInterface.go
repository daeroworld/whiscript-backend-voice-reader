package repository

import (
	"voice/reader/internal/model"
)

type IRepository interface {
	FindChunk(filename string, index int32) (*model.Chunk, error)
}
