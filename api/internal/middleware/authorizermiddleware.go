package middleware

import (
	"api/pkg"
	"context"
	"net/http"
	"strconv"
)

type AuthorizerMiddleware struct {
}

func NewAuthorizerMiddleware() *AuthorizerMiddleware {
	return &AuthorizerMiddleware{}
}

func (m *AuthorizerMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO generate middleware implement function, delete after code implementation

		token := r.Header.Get("token")
		if token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		jwt, err := pkg.ParseJwt(token)
		if err != nil {
			return
		}

		userId, _ := strconv.Atoi(jwt)

		ctx := context.WithValue(r.Context(), "userId", userId)

		// Passthrough to next handler if need
		next(w, r.WithContext(ctx))
	}
}
