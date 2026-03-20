package http

import (
	"Bozon/internal/infrastructure/cfg"
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	userCtxKey   = contextKey("userID")
	writerCtxKey = contextKey("httpResponseWriter")
)

func AuthMiddleware(next http.Handler) http.Handler {
	localConfig := cfg.Load()

	return http.HandlerFunc(func(respWriter http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), writerCtxKey, respWriter)
		var tokenString string

		cookie, err := r.Cookie("access_token")
		if err == nil {
			tokenString = cookie.Value
		} else {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				scheme, token, ok := strings.Cut(authHeader, "Bearer ")
				if ok && strings.EqualFold(scheme, "Bearer") {
					tokenString = token
				}
			}
		}

		if tokenString == "" {
			next.ServeHTTP(respWriter, r.WithContext(ctx))
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return localConfig.JWTSecret, nil
		})

		if err != nil || !token.Valid {
			http.SetCookie(respWriter, &http.Cookie{
				Name:     "access_token",
				Value:    "",
				MaxAge:   -1,
				HttpOnly: true,
			})
			http.Error(respWriter, `{"error": "invalid token"}`, http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(respWriter, `{"error": "invalid token claim"}`, http.StatusUnauthorized)
			return
		}

		userID, ok := claims["user_id"]
		if !ok {
			http.Error(respWriter, `{"error": "token missing user_id"}`, http.StatusUnauthorized)
			return
		}

		userIdFloat, ok := userID.(float64)
		if !ok {
			http.Error(respWriter, `{"error": "invalid user_id format"}`, http.StatusUnauthorized)
			return
		}

		id := int64(userIdFloat)

		ctx = context.WithValue(ctx, userCtxKey, id)
		next.ServeHTTP(respWriter, r.WithContext(ctx))
	})
}

func GetUserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userCtxKey).(int64)
	return id, ok
}

func GetResponseWriter(ctx context.Context) (http.ResponseWriter, bool) {
	respWriter, ok := ctx.Value(writerCtxKey).(http.ResponseWriter)
	return respWriter, ok
}
