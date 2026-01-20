package middleware

import (
	"RateLimite_GoExpert/internal/limiter"
	"RateLimite_GoExpert/pkg/config"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockStorage struct {
	counts  map[string]int
	blocked map[string]bool
}

func (m *MockStorage) Increment(ctx context.Context, key string) (int, error) {
	m.counts[key]++
	return m.counts[key], nil
}

func (m *MockStorage) Get(ctx context.Context, key string) (int, error) {
	return m.counts[key], nil
}

func (m *MockStorage) SetExpiration(ctx context.Context, key string, seconds int) error {
	return nil
}

func (m *MockStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	return m.blocked[key], nil
}

func (m *MockStorage) Block(ctx context.Context, key string, seconds int) error {
	m.blocked[key] = true
	return nil
}

func TestRateLimiterMiddleware(t *testing.T) {
	storage := &MockStorage{
		counts:  make(map[string]int),
		blocked: make(map[string]bool),
	}
	l := limiter.NewLimiter(storage)
	cfg := config.Config{
		DefaultIPLimit: 2,
		DefaultIPBlock: 60,
		TokenLimits: map[string]config.TokenConfig{
			"valid-token": {Limit: 5, Block: 120},
		},
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mw := RateLimiterMiddleware(l, cfg)(nextHandler)

	t.Run("Allow IP within limit", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		rr := httptest.NewRecorder()

		mw.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code, "Esperado status 200")
	})

	t.Run("Block IP over limit", func(t *testing.T) {
		// Já teve 1 req no teste anterior. Limite é 2.
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "192.168.1.1:1234"

		// Segunda req
		mw.ServeHTTP(httptest.NewRecorder(), req)

		// Terceira req (bloqueia)
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusTooManyRequests, rr.Code, "Esperado status 429")

		expectedMsg := "you have reached the maximum number of requests or actions allowed within a certain time frame"
		assert.Equal(t, expectedMsg, rr.Body.String(), "Mensagem inesperada")
	})

	t.Run("Allow Token with higher limit", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("API_KEY", "valid-token")
		rr := httptest.NewRecorder()

		// Fazer 3 requisições (mais que o limite de IP que é 2)
		for i := 0; i < 3; i++ {
			rr = httptest.NewRecorder()
			mw.ServeHTTP(rr, req)
			assert.Equal(t, http.StatusOK, rr.Code, "Req %d: Esperado status 200 para token", i+1)
		}
	})
}
