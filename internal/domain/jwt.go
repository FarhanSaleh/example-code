package domain

import "github.com/golang-jwt/jwt/v5"

// Struct untuk menampung data login dari user
type Credentials struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

// Struct untuk payload JWT (Claims)
type Claims struct {
    Username string `json:"username"`
    jwt.RegisteredClaims
}