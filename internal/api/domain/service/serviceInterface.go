package service

type IService interface {
	GetChunk(string, uint) ([]byte, error)
}
