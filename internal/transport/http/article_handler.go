package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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

func parseListArticlesRequest(r *http.Request) (listArticlesRequest, error) {
	query := r.URL.Query()

	request := listArticlesRequest{
		Query:  query.Get("query"),
		Author: query.Get("author"),
		Cursor: query.Get("cursor"),
	}

	if limit := query.Get("limit"); limit != "" {
		value, err := strconv.Atoi(limit)
		if err != nil {
			return listArticlesRequest{}, err
		}

		request.Limit = value
	}

	return request, nil
}

func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	request, err := parseListArticlesRequest(r)
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_QUERY_PARAMETER",
			"Invalid query parameter",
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

	var cursor *article.ArticleCursor

	if request.Cursor != "" {
		cursor, err = decodeCursor(request.Cursor)
		if err != nil {
			writeError(
				w,
				http.StatusBadRequest,
				"INVALID_CURSOR",
				"Invalid cursor",
				nil,
			)
			return
		}
	}

	input := article.ListArticlesInput{
		Query:  request.Query,
		Author: request.Author,
		Limit:  request.Limit,
		Cursor: cursor,
	}

	result, err := h.service.List(r.Context(), input)
	if err != nil {
		if errors.Is(err, article.ErrInvalidArticleLimit) {
			writeError(
				w,
				http.StatusBadRequest,
				"INVALID_ARTICLE_LIMIT",
				"Article limit must be between 1 and 100",
				nil,
			)
			return
		}

		writeError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
			"An unexpected error occurred",
			nil,
		)
		return
	}

	response, err := toListArticlesResponse(result)
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
			"An unexpected error occurred",
			nil,
		)
		return
	}

	writeSuccess(
		w,
		http.StatusOK,
		"Articles retrieved successfully",
		response,
	)
}
