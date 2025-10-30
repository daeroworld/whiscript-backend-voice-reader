package handler

import (
	"context"
	"voice/reader/internal/api/application/controller"

	pb "github.com/daeroworld/shared/proto/voice"
)

type GRPCHandler struct {
	pb.UnimplementedVoiceReaderServer
	ctrl controller.IController
}

func NewGRPCHandler(ctrl controller.IController) *GRPCHandler {
	return &GRPCHandler{ctrl: ctrl}
}

func (h *GRPCHandler) Count(ctx context.Context, req *pb.VoiceCountRequest) (*pb.VoiceCountResponse, error) {
	return nil, nil
}
func (h *GRPCHandler) Retrieve(ctx context.Context, req *pb.VoiceRetrieveRequest) (*pb.VoiceRetrieveResponse, error) {
	res, err := h.ctrl.GetChunk(req.GetId(), req.GetIndex())

	return &pb.VoiceRetrieveResponse{
		Chunk: res,
	}, err
}
