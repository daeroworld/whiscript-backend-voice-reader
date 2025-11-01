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

func (ctrl *Controller) Count(id string) (int32, error) {
	count, err := ctrl.svc.CountTotalChunk(id)
	return count, err
}

func (ctrl *Controller) GetChunk(id string, index int32) ([]byte, error) {
	chunk, err := ctrl.svc.GetChunk(id, index)
	return chunk, err
}
