package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// PreAuthTokenMinutes es cuánto vive el token intermedio emitido tras validar la contraseña,
// mientras se espera el segundo factor (TOTP). No es configurable: siempre corto.
const PreAuthTokenMinutes = 5

type Claims struct {
	IDUsuario uint32 `json:"id_usuario"`
	IDSesion  uint64 `json:"id_sesion"`
	jwt.RegisteredClaims
}

// PreAuthClaims identifica a un usuario que ya validó su contraseña pero todavía no
// completó el segundo factor (TOTP). No debe aceptarse en ningún endpoint protegido
// normal — solo en /auth/login/verify-mfa.
type PreAuthClaims struct {
	IDUsuario uint32 `json:"id_usuario"`
	jwt.RegisteredClaims
}

func GenerateToken(idUsuario uint32, idSesion uint64, secret string, expirationMinutes int) (string, error) {
	claims := Claims{
		IDUsuario: idUsuario,
		IDSesion:  idSesion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expirationMinutes) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseToken(tokenString, secret string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("token inválido")
	}

	return claims, nil
}

func GeneratePreAuthToken(idUsuario uint32, secret string) (string, error) {
	claims := PreAuthClaims{
		IDUsuario: idUsuario,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(PreAuthTokenMinutes * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParsePreAuthToken(tokenString, secret string) (*PreAuthClaims, error) {
	claims := &PreAuthClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("token inválido")
	}

	return claims, nil
}
