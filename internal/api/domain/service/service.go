package service

import (
	"voice/reader/internal/api/infrastructure/repository"
)

type Service struct {
	chunkRepo repository.IRepository
}

func NewService(chunkRepo repository.IRepository) *Service {
	return &Service{
		chunkRepo: chunkRepo,
	}
}

func (svc *Service) GetChunk(filename string, index int32) ([]byte, error) {
	entity, err := svc.chunkRepo.FindChunk(filename, index)
	return entity.ChunkData, err
}
