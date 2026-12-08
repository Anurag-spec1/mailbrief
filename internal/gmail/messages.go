package gmail

import (
	"context"
	"fmt"
)

type MessageMeta struct {
	ID       string
	ThreadID string
}

func (c *Client) ListUnreadMessages(ctx context.Context, limit int) ([]MessageMeta, error) {
	call := c.service.Users.Messages.List("me").
		Q("is:unread").
		MaxResults(int64(limit))

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("list Gmail messages: %w", err)
	}

	messages := make([]MessageMeta, 0, len(response.Messages))
	for _, message := range response.Messages {
		messages = append(messages, MessageMeta{
			ID:       message.Id,
			ThreadID: message.ThreadId,
		})
	}

	return messages, nil
}
