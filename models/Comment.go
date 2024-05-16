package models

type Comment struct {
	ID        int    `json:"id"`
	Text      string `json:"text"`
	PostId    int    `json:"post_id"`
	CreatedAt string `json:"created_at"`
}
