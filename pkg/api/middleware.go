package api

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")

		if len(pass) > 0 {

			cookie, err := r.Cookie("token")
			if err != nil {
				WriteJson(w, ResponseError{Error: "Authentification required"}, http.StatusUnauthorized)
				return
			}

			tokenStr := cookie.Value
			claims := jwt.MapClaims{}

			token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
				return []byte(pass), nil
			})

			if err != nil || !token.Valid {
				WriteJson(w, ResponseError{Error: "Authentication required"}, http.StatusUnauthorized)
				return
			}

			hash := sha256.Sum256([]byte(pass))
			if claims["hash"] != fmt.Sprintf("%x", hash) {
				WriteJson(w, ResponseError{Error: "Authentication required"}, http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}
