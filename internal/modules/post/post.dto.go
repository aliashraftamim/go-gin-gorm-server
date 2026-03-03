package post

type CreatePostDto struct {
	Title    string `json:"title" binding:"required"`
	PostBody string `json:"postBody" binding:"required"`
}

type UpdatePostDto struct {
	Title    string `json:"title"`
	PostBody string `json:"postBody"`
}
