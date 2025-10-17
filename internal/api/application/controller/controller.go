package controller

import (
	"voice/reader/internal/api/domain/service"
)

type Controller struct {
	svc service.IService
}

func NewController(svc service.IService) *Controller {
	return &Controller{
		svc: svc,
	}
}

func (ctrl *Controller) GetChunk(ID string, index uint) ([]byte, error) {
	chunk, err := ctrl.svc.GetChunk(ID, index)
	return chunk, err
}
