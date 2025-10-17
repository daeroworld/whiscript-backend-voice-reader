package service

import (
	"voice/reader/internal/api/infrastructure/repository"

	"github.com/google/uuid"
)

type Service struct {
	chunkRepo repository.IRepository
}

func NewService(chunkRepo repository.IRepository) *Service {
	return &Service{
		chunkRepo: chunkRepo,
	}
}

func (svc *Service) GetChunk(ID string, index uint) ([]byte, error) {
	fileID, err := uuid.Parse(ID)
	entity, err := svc.chunkRepo.FindByFileIDAndIndex(fileID, index)
	return entity.ChunkData, err
}
