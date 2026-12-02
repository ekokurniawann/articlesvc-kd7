package http

import stdhttp "net/http"

func NewRouter(articleHandler *ArticleHandler) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("GET /health", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("POST /articles", articleHandler.Create)
	mux.HandleFunc("GET /articles", articleHandler.List)

	return mux
}
