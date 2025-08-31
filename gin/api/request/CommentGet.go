package request

type CommentGet struct {
	Name string `json:"name" form:"name"`
	Id   int    `json:"id" form:"id"`
}
