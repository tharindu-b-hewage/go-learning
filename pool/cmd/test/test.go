package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type example struct {
	Name string `json:"name"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/{name}", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("handling request...")
		_, err := fmt.Fprintln(w, "path para: ", r.PathValue("name"))
		if err != nil {
			logger.Error("Failed writing to http response")
			return
		}
	})
	logger.Info("Serving at :8080...")
	http.ListenAndServe(":8080", mux)
}
