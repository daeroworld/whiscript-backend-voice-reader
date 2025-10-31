package repository

import (
	sharedModel "github.com/daeroworld/shared/model"
)

type IRepository interface {
	FindChunk(filename string, index int32) (*sharedModel.Chunk, error)
}
