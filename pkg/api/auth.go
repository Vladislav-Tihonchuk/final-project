package api

import (
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// смотрим наличие пароля
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var jwtK string // JWT-токен из куки
			// получаем куку
			cookie, err := r.Cookie("token")
			if err == nil {
				jwtK = cookie.Value
			}
			var valid bool
			// здесь код для валидации и проверки JWT-токена
			token, err := jwt.Parse(jwtK, func(t *jwt.Token) (interface{}, error) {
				return secret, nil
			})

			if err == nil {
				if token.Valid {
					pas, ok := token.Claims.(jwt.MapClaims)
					if ok {
						if pas["password"] == pass {
							valid = true
						}
					}
				}
			}
			if !valid {
				// возвращаем ошибку авторизации 401
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}
