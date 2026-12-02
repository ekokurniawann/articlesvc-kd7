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

	if len(fields) != 2 {
		t.Fatalf("expected 2 validation errors, got %d", len(fields))
	}

	expected := map[string]bool{
		"title": false,
		"body":  false,
	}

	for _, field := range fields {
		if _, ok := expected[field.Field]; !ok {
			t.Errorf("unexpected field error: %s", field.Field)
			continue
		}

		expected[field.Field] = true
	}

	for field, found := range expected {
		if !found {
			t.Errorf("expected validation error for field %s", field)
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

	if len(fields) != 2 {
		t.Fatalf("expected 2 validation errors, got %d", len(fields))
	}
}
