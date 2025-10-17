package handler

import "github.com/gin-gonic/gin"

type IHandler interface {
	GetChunk(c *gin.Context)
}
