package models

type Post struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	PreviewText string `json:"preview_text"`
	Body        string `json:"body"`
	Likes       int    `json:"likes"`
	Dislikes    int    `json:"dislikes"`
	CreatedAt   string `json:"created_at"`
}
