package middleware

import (
	"RateLimite_GoExpert/internal/limiter"
	"RateLimite_GoExpert/pkg/config"
	"net"
	"net/http"
)

func RateLimiterMiddleware(l *limiter.Limiter, cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("API_KEY")
			var key string
			var limit int
			var blockSeconds int

			if token != "" {
				key = "token:" + token
				if tConfig, ok := cfg.TokenLimits[token]; ok {
					limit = tConfig.Limit
					blockSeconds = tConfig.Block
				} else {
					limit = 10
					blockSeconds = 300
				}
			} else {
				ip, _, _ := net.SplitHostPort(r.RemoteAddr)
				key = "ip:" + ip
				limit = cfg.DefaultIPLimit
				blockSeconds = cfg.DefaultIPBlock
			}

			allowed, err := l.Allow(r.Context(), key, limit, blockSeconds)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
