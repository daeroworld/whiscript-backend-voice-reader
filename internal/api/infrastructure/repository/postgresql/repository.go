package postgresql

import (
	"voice/reader/internal/model"

	"github.com/daeroworld/shared/database"
)

type ChunkRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewRepository(postgresql *database.PostgresqlWrapper) *ChunkRepository {
	return &ChunkRepository{
		postgresql: postgresql,
	}
}

func (repo *ChunkRepository) FindChunk(filename string, index int32) (*model.Chunk, error) {
	var chunk model.Chunk
	err := repo.postgresql.Driver.
		Where("filename = ? AND index = ?", filename, index).
		First(&chunk).Error

	if err != nil {
		return nil, err
	}

	return &chunk, nil
}
