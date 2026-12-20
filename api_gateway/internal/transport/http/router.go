package httptransport

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func NewRouter(ordersURL string, paymentsURL string) (http.Handler, error) {
	mux := http.NewServeMux()
	registerAssets(mux)

	orders, err := newProxy(ordersURL)
	if err != nil {
		return nil, err
	}
	payments, err := newProxy(paymentsURL)
	if err != nil {
		return nil, err
	}

	mux.Handle("/api/v1/orders", orders)
	mux.Handle("/api/v1/orders/", orders)
	mux.Handle("/api/v1/accounts", payments)
	mux.Handle("/api/v1/accounts/", payments)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux, nil
}

func newProxy(address string) (http.Handler, error) {
	target, err := url.Parse(address)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return nil, fmt.Errorf("invalid upstream URL %q", address)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("upstream unavailable", "error", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"code":"BAD_GATEWAY","message":"service unavailable"}}`))
		},
	}, nil
}
