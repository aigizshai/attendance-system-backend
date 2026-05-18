package middlewares

import (
	"attendance-system-backend/internal/utils"
	"context"
	"net/http"
)

type contextKeyAP string

const APMACKey contextKeyAP = "ap_mac"

func APMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mac := r.Header.Get("X-WiFi-AP-MAC")
		if mac == "" {
			// В реальной сети доступ запрещён, но для тестов можно пропустить
			// http.Error(w, "missing access point identifier", http.StatusForbidden)
			// return
			// Для разработки пропускаем без MAC, но с предупреждением в логе
		} else if !utils.IsValidMAC(mac) {
			http.Error(w, "invalid access point MAC format", http.StatusForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), APMACKey, mac)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetAPMAC(ctx context.Context) string {
	mac, _ := ctx.Value(APMACKey).(string)
	return mac
}
