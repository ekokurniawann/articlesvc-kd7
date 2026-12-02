package article

type ListArticlesResult struct {
	Articles   []Article
	NextCursor *ArticleCursor
	HasNext    bool
}
