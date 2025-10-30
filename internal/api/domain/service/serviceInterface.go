package service

type IService interface {
	GetChunk(string, int32) ([]byte, error)
}
