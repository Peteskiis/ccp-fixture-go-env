// E2E fixture for `ccp compute deploy` env-precedence tests in
// Peteskiis/cluster-infra (#165).
//
// Exposes two routes:
//   GET /env/<KEY>  -> plain-text value of os.Getenv(KEY), empty if unset
//   GET /health     -> 200 OK
//
// Listens on $PORT (defaults to 8080). Nothing else is special — the suite
// asserts that the env vars the workload sees match the documented merge of
// .env + cluster.toml [env] + --env CLI flags.
package main

import (
	"net/http"
	"os"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/env/", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/env/")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(os.Getenv(key)))
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	_ = http.ListenAndServe(":"+port, mux)
}
