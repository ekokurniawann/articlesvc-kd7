package article

import "time"

type CreateArticleInput struct {
	AuthorID string
	Title    string
	Body     string
}

type ArticleCursor struct {
	CreatedAt time.Time
	ID        string
}

type ListArticlesInput struct {
	Query  string
	Author string
	Limit  int
	Cursor *ArticleCursor
}
