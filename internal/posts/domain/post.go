package domain

import "time"

var EmptyPost Post

type Post struct {
	ID              int64     `db:"id"`
	AuthorId        int64     `db:"author_id"`
	Content         string    `db:"content"`
	ResponseAllowed bool      `db:"response_allowed"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

func NewPost(authorId int64, content string, responseAllowed bool) Post {
	return Post{
		AuthorId:        authorId,
		Content:         content,
		ResponseAllowed: responseAllowed,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
}
