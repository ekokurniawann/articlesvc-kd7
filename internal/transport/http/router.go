package http

import stdhttp "net/http"

func NewRouter() stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("GET /health", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Write([]byte("OK"))
	})

	return mux
}
