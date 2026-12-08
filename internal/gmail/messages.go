package gmail

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type MessageMeta struct {
	ID       string
	ThreadID string
	From     string
	Subject  string
	Date     time.Time
	Snippet  string
}

func (c *Client) ListUnreadMessages(ctx context.Context, limit int) ([]MessageMeta, error) {
	query := "is:unread"

	response, err := c.service.Users.Messages.List("me").
		Q(query).
		MaxResults(int64(limit)).
		Context(ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf("could not list Gmail messages: %w", err)
	}

	messages := make([]MessageMeta, 0, len(response.Messages))

	for _, reference := range response.Messages {
		message, err := c.GetMessage(ctx, reference.Id)
		if err != nil {
			return nil, fmt.Errorf("could not get message %s: %w", reference.Id, err)
		}

		messages = append(messages, message)
	}

	return messages, nil
}

func (c *Client) GetMessage(ctx context.Context, messageID string) (MessageMeta, error) {
	message, err := c.service.Users.Messages.Get("me", messageID).
		Format("metadata").
		Context(ctx).
		Do()

	if err != nil {
		return MessageMeta{}, fmt.Errorf("could not get Gmail message: %w", err)
	}

	meta := MessageMeta{
		ID:       message.Id,
		ThreadID: message.ThreadId,
		Snippet:  message.Snippet,
	}

	for _, header := range message.Payload.Headers {
		switch strings.ToLower(header.Name) {
		case "from":
			meta.From = header.Value
		case "subject":
			meta.Subject = header.Value
		case "date":
			if parsed, err := parseGmailDate(header.Value); err == nil {
				meta.Date = parsed
			}
		}
	}

	return meta, nil
}

func parseGmailDate(value string) (time.Time, error) {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"2 Jan 2006 15:04:05 -0700",
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("could not parse Gmail date: %s", value)
}