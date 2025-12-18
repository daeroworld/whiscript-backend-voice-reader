package service

import (
	"voice/reader/internal/api/infrastructure/repository/postgresql"
)

type Service struct {
	fileRepo  *postgresql.FileRepository
	chunkRepo *postgresql.ChunkRepository
}

func NewService(fileRepo *postgresql.FileRepository, chunkRepo *postgresql.ChunkRepository) *Service {
	return &Service{
		fileRepo:  fileRepo,
		chunkRepo: chunkRepo,
	}
}

func (svc *Service) GetChunk(filename string, index int32) ([]byte, error) {
	entity, err := svc.chunkRepo.FindChunk(filename, index)
	if err != nil {
		return nil, err
	}
	return entity.Data, err
}

func (svc *Service) CountTotalChunk(id string) (int32, error) {
	file, err := svc.fileRepo.FindByFilename(id)
	if err != nil {
		return 0, err
	}
	return int32(file.TotalChunks), err
}
