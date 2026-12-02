package http

import (
	"encoding/base64"
	"testing"
	"time"

	"articlesvc-kd7/internal/article"
)

func TestEncodeCursor(t *testing.T) {
	cursor := article.ArticleCursor{
		CreatedAt: time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC),
		ID:        "article-123",
	}

	token, err := encodeCursor(cursor)
	if err != nil {
		t.Fatal(err)
	}

	if token == "" {
		t.Fatal("expected non-empty cursor token")
	}

	decoded, err := decodeCursor(token)
	if err != nil {
		t.Fatal(err)
	}

	if !decoded.CreatedAt.Equal(cursor.CreatedAt) {
		t.Errorf(
			"expected CreatedAt %v, got %v",
			cursor.CreatedAt,
			decoded.CreatedAt,
		)
	}

	if decoded.ID != cursor.ID {
		t.Errorf(
			"expected ID %q, got %q",
			cursor.ID,
			decoded.ID,
		)
	}
}

func TestDecodeCursor_InvalidEncoding(t *testing.T) {
	_, err := decodeCursor("%%%invalid%%%")
	if err == nil {
		t.Fatal("expected error for invalid encoding")
	}
}

func TestDecodeCursor_InvalidPayload(t *testing.T) {
	token := base64.RawURLEncoding.EncodeToString(
		[]byte("not-json"),
	)

	_, err := decodeCursor(token)
	if err == nil {
		t.Fatal("expected error for invalid payload")
	}
}

func TestDecodeCursor_MissingCreatedAt(t *testing.T) {
	token := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"id":"article-123"}`),
	)

	_, err := decodeCursor(token)
	if err == nil {
		t.Fatal("expected error for missing created_at")
	}
}

func TestDecodeCursor_MissingID(t *testing.T) {
	token := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"created_at":"2026-12-03T01:00:00Z"}`),
	)

	_, err := decodeCursor(token)
	if err == nil {
		t.Fatal("expected error for missing id")
	}
}
