package validator

import "testing"

type testRequest struct {
	AuthorID string `json:"author_id" validate:"notblank"`
	Title    string `json:"title" validate:"notblank"`
	Body     string `json:"body" validate:"notblank"`
}

func TestValidator_Struct_Valid(t *testing.T) {
	v := New()

	request := testRequest{
		AuthorID: "1",
		Title:    "Understanding Go",
		Body:     "Learning Go REST API",
	}

	fields := v.Struct(request)

	if len(fields) != 0 {
		t.Fatalf("expected no validation errors, got %v", fields)
	}
}

func TestValidator_Struct_Invalid(t *testing.T) {
	v := New()

	request := testRequest{
		AuthorID: "1",
		Title:    "",
		Body:     "",
	}

	fields := v.Struct(request)

	expected := map[string]string{
		"title": "title is required",
		"body":  "body is required",
	}

	if len(fields) != len(expected) {
		t.Fatalf("expected %d validation errors, got %d", len(expected), len(fields))
	}

	for _, field := range fields {
		message, ok := expected[field.Field]
		if !ok {
			t.Errorf("unexpected field error: %s", field.Field)
			continue
		}

		if field.Message != message {
			t.Errorf(
				"expected message %q for field %s, got %q",
				message,
				field.Field,
				field.Message,
			)
		}
	}
}

func TestValidator_Struct_Whitespace(t *testing.T) {
	v := New()

	request := testRequest{
		AuthorID: "1",
		Title:    "   ",
		Body:     "\t\n",
	}

	fields := v.Struct(request)

	expected := map[string]string{
		"title": "title is required",
		"body":  "body is required",
	}

	if len(fields) != len(expected) {
		t.Fatalf("expected %d validation errors, got %d", len(expected), len(fields))
	}

	for _, field := range fields {
		message, ok := expected[field.Field]
		if !ok {
			t.Errorf("unexpected field error: %s", field.Field)
			continue
		}

		if field.Message != message {
			t.Errorf(
				"expected message %q for field %s, got %q",
				message,
				field.Field,
				field.Message,
			)
		}
	}
}
