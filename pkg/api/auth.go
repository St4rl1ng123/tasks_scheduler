// api/signin
// JWT-token
// middleware auth()
// зaщита API
package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// secret-key для подписи JWT
var jwtKey = []byte("secret-key")

// структура запроса
type SigninRequest struct {
	Password string `json:"password"`
}

// структура JWT claims
type Claims struct {
	Hash string `json:"hash"`
	jwt.RegisteredClaims
}

// обработчик /api/signin
func signinHandler(w http.ResponseWriter, r *http.Request) {
	// переменная JSON-запросы
	var req SigninRequest
	// read JSON
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": "invalid json",
		}, http.StatusBadRequest)
		return
	}

	// пароль из ENV
	pass := os.Getenv("TODO_PASSWORD")

	// сравниваем пароли
	if req.Password != pass {
		writeJSON(w, map[string]string{
			"error": "Неверный пароль",
		}, http.StatusUnauthorized)
		return
	}

	// создаём hash пароля
	hash := sha256.Sum256([]byte(pass))

	// получаем токен
	claims := Claims{
		Hash: hex.EncodeToString(hash[:]),

		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				// указываем когда токен перестанет действовать
				time.Now().Add(8 * time.Hour),
			),
		},
	}

	// создаём new JWT with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// подписываем токен secret key
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": "token error",
		}, http.StatusInternalServerError)
		return
	}

	// отправляем JWT-токен
	writeJSON(w, map[string]string{
		"token": tokenString,
	}, http.StatusOK)
}

// middleware auth()
func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// пароль из ENV
		pass := os.Getenv("TODO_PASSWORD")

		// если пароль не задан -
		// пропускаем (без авторизации)
		if len(pass) == 0 {
			next(w, r)
			return
		}
		// сохранение JWT из куки
		var tokenStr string

		// we r get to COOKIE!
		cookie, err := r.Cookie("token")
		if err == nil {
			tokenStr = cookie.Value
		}

		// валидность токена
		var valid bool

		// если токен существует
		if tokenStr != "" {
			// парсим JWT токен
			token, err := jwt.Parse(tokenStr,
				func(token *jwt.Token) (any, error) {
					// возвращаем ключ для проверки подписи
					return jwtKey, nil
				})

			// если токен есть
			if err == nil && token.Valid {
				// получаем данные из JWT
				claims, ok := token.Claims.(jwt.MapClaims)

				// если claims успешно
				if ok {
					// получаем hash из токена
					tokenHash, ok := claims["hash"].(string)

					if ok {
						// hash текущего пароля
						hash := sha256.Sum256([]byte(pass))
						// переводим байты - в строку
						currentHash := hex.EncodeToString(hash[:])
						// сравниваем hash из токенов
						if tokenHash == currentHash {
							// token valited
							valid = true
						}
					}
				}
			}
		}
		if !valid {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		// всё успешно
		next(w, r)
	})
}
