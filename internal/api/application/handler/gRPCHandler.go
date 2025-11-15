package handler

import (
	"context"
	"voice/reader/internal/api/application/controller"

	pb "github.com/daeroworld/shared/proto/voice"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCHandler struct {
	pb.UnimplementedVoiceReaderServer
	ctrl controller.IController
}

func NewGRPCHandler(ctrl controller.IController) *GRPCHandler {
	return &GRPCHandler{ctrl: ctrl}
}

func (h *GRPCHandler) Count(ctx context.Context, req *pb.VoiceCountRequest) (*pb.VoiceCountResponse, error) {
	res, err := h.ctrl.Count(req.GetId())
	if err != nil {
		return &pb.VoiceCountResponse{
			Count: 0,
		}, status.Errorf(codes.NotFound, "count failed: %v", err)
	}
	return &pb.VoiceCountResponse{
		Count: res,
	}, err
}
func (h *GRPCHandler) Retrieve(ctx context.Context, req *pb.VoiceRetrieveRequest) (*pb.VoiceRetrieveResponse, error) {
	res, err := h.ctrl.GetChunk(req.GetId(), req.GetIndex())

	return &pb.VoiceRetrieveResponse{
		Chunk: res,
	}, err
}
