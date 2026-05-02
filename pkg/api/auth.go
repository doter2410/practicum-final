package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt"
)

type SignInRequest struct {
	Password string `json:"password"`
}

func SignInHandler(w http.ResponseWriter, r *http.Request) {
	password := os.Getenv("TODO_PASSWORD")
	var reqPassw SignInRequest
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := json.Unmarshal(buf.Bytes(), &reqPassw); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if password == reqPassw.Password {
		hash := sha256.Sum256([]byte(password))

		claims := jwt.MapClaims{"hash": fmt.Sprintf("%x", hash)}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

		tokenString, err := token.SignedString([]byte(password))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		WriteJson(w, map[string]string{"token": tokenString}, http.StatusOK)
	} else {
		WriteJson(w, ResponseError{Error: "Неправильный пароль"}, http.StatusBadRequest)
	}

}
