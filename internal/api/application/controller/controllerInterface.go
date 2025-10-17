package controller

import (
	api "github.com/daeroworld/shared/api"
)

type IController interface {
	api.IController
	GetChunk(string, uint) ([]byte, error)
}
