package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"articlesvc-kd7/internal/article"
	requestvalidator "articlesvc-kd7/internal/validator"
)

type ArticleHandler struct {
	service   *article.Service
	validator *requestvalidator.Validator
}

func NewArticleHandler(
	service *article.Service,
	validator *requestvalidator.Validator,
) *ArticleHandler {
	return &ArticleHandler{
		service:   service,
		validator: validator,
	}
}

func toValidationErrorDetails(
	fields []requestvalidator.FieldError,
) []validationErrorDetail {
	details := make([]validationErrorDetail, 0, len(fields))

	for _, field := range fields {
		details = append(details, validationErrorDetail{
			Field:   field.Field,
			Message: field.Message,
		})
	}

	return details
}

func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request createArticleRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Invalid request body",
			nil,
		)
		return
	}

	fields := h.validator.Struct(request)
	if len(fields) > 0 {
		writeError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"Request validation failed",
			toValidationErrorDetails(fields),
		)
		return
	}

	input := article.CreateArticleInput{
		AuthorID: request.AuthorID,
		Title:    request.Title,
		Body:     request.Body,
	}

	if err := h.service.Create(r.Context(), input); err != nil {
		switch {
		case errors.Is(err, article.ErrArticleAlreadyExists):
			writeError(w, http.StatusConflict, "ARTICLE_ALREADY_EXISTS", "Article already exists", nil)

		case errors.Is(err, article.ErrAuthorNotFound):
			writeError(w, http.StatusNotFound, "AUTHOR_NOT_FOUND", "Author not found", nil)

		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error", nil)
		}

		return
	}

	writeSuccess(
		w,
		http.StatusCreated,
		"Article created successfully",
		nil,
	)
}
