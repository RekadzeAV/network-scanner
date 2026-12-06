package api

import (
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// corsMiddleware добавляет CORS заголовки.
//
// Если Origin не входит в AllowedOrigins, заголовок Access-Control-Allow-Origin
// НЕ выставляется (hard-deny): раньше в этом случае ставился wildcard "*",
// что фактически разрешало кросс-доменные запросы с любого origin и сводило
// на нет белый список. Теперь недоверенный origin не получает CORS-заголовков,
// и браузер блокирует ответ.
func (h *Handler) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.config.EnableCORS {
			origin := r.Header.Get("Origin")
			allowed := false
			for _, o := range h.config.AllowedOrigins {
				if o == "*" {
					// Явный wildcard в конфигурации — разрешаем любой origin.
					allowed = true
					break
				}
				if o == origin {
					allowed = true
					break
				}
			}
			if allowed {
				if origin != "" {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				} else {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware логирует запросы
func (h *Handler) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		wrap := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrap, r)

		duration := time.Since(start)
		log.Printf("[%s] %s %s %d %v", //nolint:gosec // G706: структурный access-log; значения не используются как команды/инъекции
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			wrap.statusCode,
			duration,
		)
	})
}

// rateLimitMiddleware ограничивает количество запросов на клиентский IP
// по схеме фиксированного окна (fixed window) длиной 1 секунда.
//
// Ранее middleware был заглушкой (`_ = maxRequests`) и НЕ лимитировал запросы,
// вводя в заблуждение. Теперь при превышении лимита возвращается 429 Too Many
// Requests с заголовком Retry-After.
func (h *Handler) rateLimitMiddleware(maxRequests int) func(http.Handler) http.Handler {
	var (
		mu      sync.Mutex
		clients = make(map[string]*rateLimitEntry)
	)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if maxRequests <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			ip := clientIP(r)
			now := time.Now()

			mu.Lock()
			entry, ok := clients[ip]
			if !ok || now.Sub(entry.windowStart) >= time.Second {
				entry = &rateLimitEntry{windowStart: now, count: 0}
				clients[ip] = entry
			}
			entry.count++
			count := entry.count
			mu.Unlock()

			if count > maxRequests {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// rateLimitEntry — состояние счётчика фиксированного окна для одного IP.
type rateLimitEntry struct {
	windowStart time.Time
	count       int
}

// clientIP извлекает IP клиента, учитывая X-Forwarded-For (первый адрес)
// и X-Real-IP, с fallback на RemoteAddr без порта.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if idx := strings.IndexByte(xff, ','); idx >= 0 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// responseWriter оборачивает http.ResponseWriter для捕获 status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
