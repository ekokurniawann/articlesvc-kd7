package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"articlesvc-kd7/internal/article"
)

type cursorPayload struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

func encodeCursor(cursor article.ArticleCursor) (string, error) {
	payload := cursorPayload{
		CreatedAt: cursor.CreatedAt,
		ID:        cursor.ID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeCursor(token string) (*article.ArticleCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, errors.New("invalid cursor encoding")
	}

	var payload cursorPayload

	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, errors.New("invalid cursor payload")
	}

	if payload.CreatedAt.IsZero() || payload.ID == "" {
		return nil, errors.New("invalid cursor values")
	}

	return &article.ArticleCursor{
		CreatedAt: payload.CreatedAt,
		ID:        payload.ID,
	}, nil
}
