package keytesterweb

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"time"
)

//go:embed static
var staticFS embed.FS

// maxBody is the largest text the metrics endpoint accepts.
const maxBody = 16 << 20

// Handler serves the page and its JSON API. d is the starting selection.
//
//	GET  /                 the page
//	GET  /api/options      keyboards, layouts, settings, and defaults
//	GET  /api/keyboard     ?keyboard=ansi&layout=workman: the SVG and each key's characters
//	POST /api/metrics      a MetricsRequest: the metrics for the text
func Handler(d Defaults) http.Handler {
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // the embedded directory is part of the binary
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("GET /api/options", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, ListOptions(d))
	})
	mux.HandleFunc("GET /api/keyboard", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		resp, err := Keyboard(q.Get("keyboard"), q.Get("layout"))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
	mux.HandleFunc("POST /api/metrics", func(w http.ResponseWriter, r *http.Request) {
		var req MetricsRequest
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		resp, err := Metrics(req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// Serve listens on addr and serves Handler(d) until ctx is done. If ready is
// not nil, it is called with the page URL once the server is listening.
func Serve(ctx context.Context, addr string, d Defaults, ready func(url string)) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: Handler(d), ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(lis) }()
	if ready != nil {
		ready("http://" + lis.Addr().String() + "/")
	}
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			return fmt.Errorf("shutting down: %w", err)
		}
		if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
