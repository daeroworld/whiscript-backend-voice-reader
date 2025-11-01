package controller

import (
	api "github.com/daeroworld/shared/api"
)

type IController interface {
	api.IController
	GetChunk(id string, idx int32) ([]byte, error)
	Count(id string) (int32, error)
}
