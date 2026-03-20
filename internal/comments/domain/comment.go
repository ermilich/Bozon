package domain

import "time"

var EmptyComment Comment

type Comment struct {
	ID        int64     `db:"id"`
	PostID    int64     `db:"post_id"`
	ParentID  *int64    `db:"parent_id"`
	AuthorID  int64     `db:"author_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func NewComment(postId, authorId int64, parentId *int64, content string) Comment {
	return Comment{
		PostID:    postId,
		ParentID:  parentId,
		AuthorID:  authorId,
		Content:   content,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
