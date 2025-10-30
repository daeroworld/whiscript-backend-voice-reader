package model

type GetChunkCommand struct {
	ID    string `form:"id" binding:"required"`
	Index int32  `form:"index" binding:"required"`
}
