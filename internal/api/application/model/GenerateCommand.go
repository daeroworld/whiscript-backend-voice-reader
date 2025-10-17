package model

type GetChunkCommand struct {
	ID    string `form:"id" binding:"required"`
	Index uint   `form:"index" binding:"required"`
}
