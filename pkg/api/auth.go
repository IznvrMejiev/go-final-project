package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

func simpleToken(password string) string {
	salt := "todo-static-salt-please-change"
	h := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(h[:])
}

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		errorResponse(w, "Ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		errorResponse(w, "Аутентификация не настроена", http.StatusUnauthorized)
		return
	}

	if payload.Password != pass {
		errorResponse(w, "Неверный пароль", http.StatusUnauthorized)
		return
	}

	token := simpleToken(pass)

	cookie := &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(8 * time.Hour),
		MaxAge:   8 * 3600,
	}
	http.SetCookie(w, cookie)

	writeJson(w, http.StatusOK, map[string]string{"token": token})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass != "" {
			var jwt string
			cookie, err := r.Cookie("token")
			if err == nil {
				jwt = cookie.Value
			}

			expected := simpleToken(pass)
			if jwt != expected {

				errorResponse(w, "Authentication required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}

func staticAuth(next http.Handler, webDir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			next.ServeHTTP(w, r)
			return
		}

		if r.URL.Path == "/login.html" || strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err == nil && cookie.Value == simpleToken(pass) {
			next.ServeHTTP(w, r)
			return
		}

		// Неаутентифицированный — перенаправляем на /login.html
		http.Redirect(w, r, "/login.html", http.StatusFound)
	})
}
