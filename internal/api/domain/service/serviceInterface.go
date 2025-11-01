package service

type IService interface {
	GetChunk(string, int32) ([]byte, error)

	CountTotalChunk(id string) (int32, error)
}
