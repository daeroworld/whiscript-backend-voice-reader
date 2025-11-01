package postgresql

import (
	"github.com/daeroworld/shared/database"
	sharedModel "github.com/daeroworld/shared/model"
)

type ChunkRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewChunkRepository(postgresql *database.PostgresqlWrapper) *ChunkRepository {
	return &ChunkRepository{
		postgresql: postgresql,
	}
}

func (repo *ChunkRepository) FindChunk(filename string, index int32) (*sharedModel.Chunk, error) {
	var chunk sharedModel.Chunk
	err := repo.postgresql.Driver.
		Where("filename = ? AND index = ?", filename, index).
		First(&chunk).Error

	if err != nil {
		return nil, err
	}

	return &chunk, nil
}
