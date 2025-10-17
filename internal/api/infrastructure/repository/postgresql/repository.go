package postgresql

import (
	"voice/reader/internal/model"

	"github.com/daeroworld/shared/database"
	"github.com/google/uuid"
)

type ChunkRepository struct {
	postgresql *database.PostgresqlWrapper
}

// FindByFileIDAndIndex implements repository.IRepository.
func (repo *ChunkRepository) FindByFileIDAndIndex(fileID uuid.UUID, index uint) (*model.Chunk, error) {
	panic("unimplemented")
}

func NewRepository(postgresql *database.PostgresqlWrapper) *ChunkRepository {
	return &ChunkRepository{
		postgresql: postgresql,
	}
}

func (repo *ChunkRepository) FindChunkByFileIDAndIndex(fileID uuid.UUID, index uint) (*model.Chunk, error) {
	var chunk model.Chunk
	err := repo.postgresql.Driver.
		Where("file_id = ? AND index = ?", fileID, index).
		First(&chunk).Error

	if err != nil {
		return nil, err
	}

	return &chunk, nil
}
