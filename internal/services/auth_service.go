package services

import (
	"errors"

	"backend/internal/dto"
	"backend/internal/repositories"
	"backend/internal/utils"
)

var (
	ErrCredencialesInvalidas = errors.New("credenciales inválidas")
	ErrUsuarioInactivo       = errors.New("el usuario está inactivo")
	ErrPreAuthInvalido       = errors.New("la sesión de autenticación expiró o es inválida, inicia sesión de nuevo")
	ErrCodigoMFAInvalido     = errors.New("código de verificación inválido")
)

type AuthService struct {
	usuarioRepo       repositories.UsuarioRepository
	sesionRepo        repositories.SesionRepository
	jwtSecret         string
	jwtExpiresMinutes int
}

func NewAuthService(usuarioRepo repositories.UsuarioRepository, sesionRepo repositories.SesionRepository, jwtSecret string, jwtExpiresMinutes int) *AuthService {
	return &AuthService{
		usuarioRepo:       usuarioRepo,
		sesionRepo:        sesionRepo,
		jwtSecret:         jwtSecret,
		jwtExpiresMinutes: jwtExpiresMinutes,
	}
}

// Login valida correo+contraseña (primer factor) y emite un token intermedio de corta
// duración en vez de una sesión — falta el segundo factor (TOTP), que se completa con
// VerifyMFA. Si el usuario todavía no confirmó su MFA (primer login, o nunca llegó a
// escanear el QR), se le genera un secreto nuevo en este momento y se devuelve como
// mfa_otpauth_url para que lo enrole ahora mismo — así el QR lo ve quien realmente tiene
// el dispositivo, no el administrador que creó la cuenta.
func (s *AuthService) Login(req dto.LoginRequest) (*dto.LoginStep1Response, error) {
	usuario, err := s.usuarioRepo.FindByEmail(req.CorreoElectronico)
	if err != nil {
		return nil, ErrCredencialesInvalidas
	}

	if !utils.CheckPassword(usuario.HashContrasena, req.Password) {
		return nil, ErrCredencialesInvalidas
	}

	if !usuario.Activo {
		return nil, ErrUsuarioInactivo
	}

	preAuthToken, err := utils.GeneratePreAuthToken(usuario.IDUsuario, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	res := &dto.LoginStep1Response{
		RequiereMFA:  true,
		PreAuthToken: preAuthToken,
	}

	if !usuario.MFAConfirmado {
		secret, otpauthURL, err := utils.GenerateTOTPSecret(usuario.CorreoElectronico)
		if err != nil {
			return nil, err
		}
		usuario.MFASecret = secret
		if err := s.usuarioRepo.Update(usuario); err != nil {
			return nil, err
		}
		res.MFAOtpauthURL = otpauthURL
	}

	return res, nil
}

// VerifyMFA es el segundo paso del login: valida el código TOTP contra el pre-auth token
// emitido por Login, y solo entonces crea la sesión y emite el JWT final. Si es la primera
// vez que el usuario valida un código correctamente, queda con el MFA confirmado.
func (s *AuthService) VerifyMFA(req dto.VerifyMFARequest) (*dto.LoginResponse, error) {
	claims, err := utils.ParsePreAuthToken(req.PreAuthToken, s.jwtSecret)
	if err != nil {
		return nil, ErrPreAuthInvalido
	}

	usuario, err := s.usuarioRepo.FindByID(claims.IDUsuario)
	if err != nil {
		return nil, ErrPreAuthInvalido
	}

	if !usuario.Activo {
		return nil, ErrUsuarioInactivo
	}

	if !utils.ValidateTOTPCode(usuario.MFASecret, req.Codigo) {
		return nil, ErrCodigoMFAInvalido
	}

	if !usuario.MFAConfirmado {
		usuario.MFAConfirmado = true
		if err := s.usuarioRepo.Update(usuario); err != nil {
			return nil, err
		}
	}

	sesion, err := s.sesionRepo.Create(usuario.IDUsuario)
	if err != nil {
		return nil, err
	}

	if err := s.usuarioRepo.UpdateUltimoAcceso(usuario.IDUsuario); err != nil {
		return nil, err
	}

	token, err := utils.GenerateToken(usuario.IDUsuario, sesion.IDSesion, s.jwtSecret, s.jwtExpiresMinutes)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:   token,
		Usuario: *toUsuarioResponse(usuario),
	}, nil
}

func (s *AuthService) Logout(idSesion uint64) error {
	return s.sesionRepo.Close(idSesion)
}
