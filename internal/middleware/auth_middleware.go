package middleware

import (
	"net/http"
	"simple-api/internal/domain"
	"simple-api/pkg/helper"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = "alamak_kasus_ni"

func AuthMiddleware(next http.Handler) http.Handler {
     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
         authHeader := r.Header.Get("Authorization")
         if authHeader == "" {
              helper.SendJSON(w, http.StatusUnauthorized, domain.Response{Message: "Token tidak ditemukan"})
              return
         }

         tokenString := strings.TrimPrefix(authHeader, "Bearer ")
         if tokenString == authHeader { // Jika tidak ada prefix Bearer
             helper.SendJSON(w, http.StatusUnauthorized, domain.Response{Message: "Format token salah"})
             return
         }

         claims := &domain.Claims{}
         token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
              return []byte(jwtKey), nil
         })
         if err != nil || !token.Valid {
              helper.SendJSON(w, http.StatusUnauthorized, domain.Response{Message: "Token tidak valid"})
              return
         }
          // Lanjut ke handler berikutnya
         next.ServeHTTP(w, r)
     })
}