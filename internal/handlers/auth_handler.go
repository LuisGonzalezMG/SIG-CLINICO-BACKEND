package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.authService.Login(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCredencialesInvalidas):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrUsuarioInactivo):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo iniciar sesión")
		}
		return
	}

	utils.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) VerifyMFA(c *gin.Context) {
	var req dto.VerifyMFARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.authService.VerifyMFA(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPreAuthInvalido):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrCodigoMFAInvalido):
			utils.Error(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, services.ErrUsuarioInactivo):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo verificar el código")
		}
		return
	}

	utils.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	idSesion := c.MustGet(middleware.ContextSesionIDKey).(uint64)

	if err := h.authService.Logout(idSesion); err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo cerrar la sesión")
		return
	}

	c.Status(http.StatusNoContent)
}
