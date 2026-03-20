package services

import (
	"Bozon/internal/comments/domain"
	"os"
	"slices"
	"strconv"
	"sync"
)

type CommentHub struct {
	mu       sync.RWMutex
	channels map[string][]chan *domain.Comment
}

func NewCommentSubscribe() *CommentHub {
	return &CommentHub{
		channels: make(map[string][]chan *domain.Comment),
	}
}

func (c *CommentHub) SubscribeToPost(id string) <-chan *domain.Comment {
	c.mu.Lock()
	defer c.mu.Unlock()

	chanBuf, err := strconv.ParseInt(os.Getenv("CHAN_BUF"), 10, 64)
	if err != nil {
		return nil
	}

	ch := make(chan *domain.Comment, chanBuf)
	c.channels[id] = append(c.channels[id], ch)

	return ch
}

func (c *CommentHub) UnsubscribeFromPost(id string, ch <-chan *domain.Comment) {
	c.mu.Lock()
	defer c.mu.Unlock()

	subs := c.channels[id]
	for i, sub := range subs {
		if sub == ch {
			c.channels[id] = slices.Delete(subs, i, i+1)
			return
		}
	}
}

func (c *CommentHub) SendComment(postId string, comment *domain.Comment) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	subs := c.channels[postId]

	for _, ch := range subs {
		select {
		case ch <- comment:
		default:
		}
	}
}
