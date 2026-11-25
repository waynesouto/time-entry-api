package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/waynesouto/time-entry-api/internal/bootstrap"
	"github.com/waynesouto/time-entry-api/internal/config"
)

func TestSwaggerRoutesServeUIAndGeneratedDocument(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(&bootstrap.App{}, config.Config{JWTSecret: "test-secret"})

	for _, path := range []string{"/docs/index.html", "/docs/doc.json"} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, path, nil)
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", path, recorder.Code, http.StatusOK)
			}
			if path == "/docs/doc.json" {
				var spec struct {
					Paths map[string]json.RawMessage `json:"paths"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &spec); err != nil {
					t.Fatalf("decode generated Swagger document: %v", err)
				}
				if _, ok := spec.Paths["/users"]; !ok {
					t.Fatal("generated Swagger document does not include user routes")
				}
			}
		})
	}
}

func TestHealthAndMetricsEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(&bootstrap.App{}, config.Config{JWTSecret: "test-secret"})

	healthRecorder := httptest.NewRecorder()
	router.ServeHTTP(healthRecorder, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
	if healthRecorder.Code != http.StatusOK {
		t.Fatalf("GET /v1/health status = %d, want %d", healthRecorder.Code, http.StatusOK)
	}
	if !strings.Contains(healthRecorder.Body.String(), `"status":"ok"`) {
		t.Fatalf("GET /v1/health body = %q, want status ok", healthRecorder.Body.String())
	}

	metricsRecorder := httptest.NewRecorder()
	router.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/v1/health/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("GET /v1/health/metrics status = %d, want %d", metricsRecorder.Code, http.StatusOK)
	}
	if !strings.Contains(metricsRecorder.Body.String(), "time_entry_api_http_requests_total") {
		t.Fatal("GET /v1/health/metrics did not expose application request metrics")
	}
	if !strings.Contains(metricsRecorder.Body.String(), `route="/v1/health"`) {
		t.Fatal("GET /metrics did not include the health request")
	}

	for _, path := range []string{"/health", "/metrics"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
		}
	}
}

func TestRateLimitOnlyAppliesToAuthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(&bootstrap.App{}, config.Config{JWTSecret: "test-secret"})

	for i := 0; i < 5; i++ {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader("{"))
		router.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("auth request %d status = %d, want %d", i+1, recorder.Code, http.StatusBadRequest)
		}
	}

	authRecorder := httptest.NewRecorder()
	authRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/register", strings.NewReader("{"))
	router.ServeHTTP(authRecorder, authRequest)
	if authRecorder.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth auth request status = %d, want %d", authRecorder.Code, http.StatusTooManyRequests)
	}

	otherRecorder := httptest.NewRecorder()
	otherRequest := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	router.ServeHTTP(otherRecorder, otherRequest)
	if otherRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("non-auth request status = %d, want %d", otherRecorder.Code, http.StatusUnauthorized)
	}
}
