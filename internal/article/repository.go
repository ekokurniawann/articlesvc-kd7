package article

import "context"

type articleRepository interface {
	Create(ctx context.Context, article Article) error
	List(ctx context.Context, input ListArticlesInput) (ListArticlesResult, error)
}
