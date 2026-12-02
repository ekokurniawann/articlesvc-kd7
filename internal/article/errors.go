package article

import "errors"

var (
	ErrArticleAlreadyExists = errors.New("article already exists")
	ErrAuthorNotFound       = errors.New("author not found")
	ErrInvalidArticleLimit  = errors.New("invalid article limit")
)
