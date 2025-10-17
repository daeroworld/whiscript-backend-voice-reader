package handler

import (
	"fmt"
	"net/http"
	"voice/reader/internal/api/application/controller"
	"voice/reader/internal/api/application/model"

	"github.com/gin-gonic/gin"
)

type HttpHandler struct {
	ctrl controller.IController
}

func NewHttpHandler(ctrl controller.IController) *HttpHandler {
	return &HttpHandler{
		ctrl: ctrl,
	}
}

func (h *HttpHandler) GetChunk(c *gin.Context) {
	var input *model.GetChunkCommand
	if err := c.ShouldBindQuery(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	chunk, err := h.ctrl.GetChunk(input.ID, input.Index)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "audio/mpeg")
	c.Header("Content-Length", fmt.Sprintf("%d", len(chunk)))
	c.Data(http.StatusOK, "audio/mpeg", chunk)
}
