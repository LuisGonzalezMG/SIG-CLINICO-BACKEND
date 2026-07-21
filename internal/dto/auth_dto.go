package dto

type LoginRequest struct {
	CorreoElectronico string `json:"correo_electronico" binding:"required,email"`
	Password          string `json:"password" binding:"required"`
}

// LoginStep1Response se devuelve tras validar correo+password. Todavía no es una sesión
// válida: falta el segundo factor (TOTP) vía POST /auth/login/verify-mfa.
//
// MFAOtpauthURL solo viene presente cuando el usuario todavía no confirmó su MFA (primer
// login, o perdió el dispositivo antes de confirmar): el frontend debe mostrarlo como
// código QR para que lo escanee antes de mandar el código en verify-mfa. Si el usuario
// ya tiene el MFA confirmado, este campo viene vacío/ausente.
type LoginStep1Response struct {
	RequiereMFA   bool   `json:"requiere_mfa"`
	PreAuthToken  string `json:"pre_auth_token"`
	MFAOtpauthURL string `json:"mfa_otpauth_url,omitempty"`
}

type VerifyMFARequest struct {
	PreAuthToken string `json:"pre_auth_token" binding:"required"`
	Codigo       string `json:"codigo" binding:"required,len=6,numeric"`
}

type LoginResponse struct {
	Token   string          `json:"token"`
	Usuario UsuarioResponse `json:"usuario"`
}
