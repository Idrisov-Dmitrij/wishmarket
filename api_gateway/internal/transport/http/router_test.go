package httptransport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGatewayRoutesWithoutChangingPayload(t *testing.T) {
	router, err := NewRouter("http://orders:8081", "http://payments:8082")
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })

	for _, test := range []struct {
		method string
		path   string
		host   string
	}{
		{"GET", "/api/v1/orders/42", "orders:8081"},
		{"POST", "/api/v1/orders", "orders:8081"},
		{"POST", "/api/v1/accounts", "payments:8082"},
		{"POST", "/api/v1/accounts/top-up", "payments:8082"},
	} {
		t.Run(test.path, func(t *testing.T) {
			payload := ""
			if test.method == "POST" {
				payload = `{"amount":42}`
			}
			http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host != test.host || r.URL.Path != test.path || r.Method != test.method || r.Header.Get("X-User-ID") != "student" {
					t.Fatalf("unexpected upstream request: %+v", r)
				}
				if payload != "" {
					body, err := io.ReadAll(r.Body)
					if err != nil || string(body) != payload {
						t.Fatalf("body = %s, err = %v", body, err)
					}
				}
				return &http.Response{
					StatusCode: http.StatusConflict,
					Header:     http.Header{},
					Body:       io.NopCloser(strings.NewReader("conflict")),
				}, nil
			})
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(payload))
			request.Header.Set("X-User-ID", "student")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)
			if w.Code != http.StatusConflict || w.Body.String() != "conflict" {
				t.Fatalf("response = %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestEmbeddedDocs(t *testing.T) {
	router, err := NewRouter("http://orders", "http://payments")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/swagger/", "/openapi.yaml", "/swagger-assets/swagger-ui-bundle.js", "/web/app.js", "/health"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Fatalf("%s: status %d, size %d", path, w.Code, w.Body.Len())
		}
	}
}
