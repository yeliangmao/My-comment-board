package request

type CommentPosts struct {
	Data string `json:"data" form:"data" binding:"required"`
	Id   int    `json:"id" form:"id"`
	Name string `json:"name" form:"name"`
	Pid  int    `json:"pid" form:"pid"`
}
