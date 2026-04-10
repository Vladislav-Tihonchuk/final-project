package api

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("secret")

type PasswordStuct struct {
	Password string `json:"password"`
}

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	var pas PasswordStuct
	err := json.NewDecoder(r.Body).Decode(&pas)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "reading error",
		})
		return
	}
	password := os.Getenv("TODO_PASSWORD")
	if pas.Password != password {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "invalid password",
		})
		return
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"password": password})
	tokStr, err := tok.SignedString(secret)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "token error",
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"token": tokStr})
}
