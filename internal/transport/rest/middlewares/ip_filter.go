package middlewares

import (
	"attendance-system-backend/internal/config"
	"net"
	"net/http"
)

// IPFilterMiddleware проверяет, что IP-адрес клиента входит в разрешённые подсети
func IPFilterMiddleware(cfg *config.Config) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Извлекаем IP из RemoteAddr
			ipStr, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				// Если не удалось разделить, используем как есть (например, для IPv6 без порта)
				ipStr = r.RemoteAddr
			}
			ip := net.ParseIP(ipStr)
			if ip == nil {
				http.Error(w, "invalid IP address", http.StatusForbidden)
				return
			}

			// Проверяем, входит ли IP в одну из разрешённых подсетей
			allowed := false
			for _, cidr := range cfg.AllowedSubnets {
				_, subnet, err := net.ParseCIDR(cidr)
				if err != nil {
					// Логируем ошибку, но продолжаем
					continue
				}
				if subnet.Contains(ip) {
					allowed = true
					break
				}
			}

			if !allowed {
				http.Error(w, "access denied from this IP", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
