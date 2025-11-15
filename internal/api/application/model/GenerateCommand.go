package model

type GetChunkCommand struct {
	Id    string `form:"id" binding:"required"`
	Index int32  `form:"index" binding:"required"`
}
