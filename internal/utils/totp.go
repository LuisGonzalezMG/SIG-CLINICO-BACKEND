package utils

import (
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const totpIssuer = "SIG-CLINICA"

// GenerateTOTPSecret crea un secreto TOTP nuevo para un usuario y la URI otpauth://
// que se debe mostrar como código QR para que la escanee con Google Authenticator
// (o cualquier app compatible).
func GenerateTOTPSecret(correoElectronico string) (secret string, otpauthURL string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      totpIssuer,
		AccountName: correoElectronico,
	})
	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

// ValidateTOTPCode valida un código de 6 dígitos contra el secreto del usuario.
func ValidateTOTPCode(secret, code string) bool {
	valid, _ := totp.ValidateCustom(code, secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	return valid
}
