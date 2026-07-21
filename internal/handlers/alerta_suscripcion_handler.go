package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type AlertaSuscripcionHandler struct {
	suscripcionService *services.AlertaSuscripcionService
}

func NewAlertaSuscripcionHandler(suscripcionService *services.AlertaSuscripcionService) *AlertaSuscripcionHandler {
	return &AlertaSuscripcionHandler{suscripcionService: suscripcionService}
}

// Suscribir suscribe al usuario autenticado (no a otro) a una configuración de alerta.
func (h *AlertaSuscripcionHandler) Suscribir(c *gin.Context) {
	idConfig, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	suscripcion, err := h.suscripcionService.Suscribir(idConfig, idUsuario)
	if err != nil {
		if errors.Is(err, services.ErrConfiguracionAlertaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la suscripción")
		return
	}

	utils.Success(c, http.StatusCreated, suscripcion)
}

// Desuscribir quita al usuario autenticado de una configuración de alerta.
func (h *AlertaSuscripcionHandler) Desuscribir(c *gin.Context) {
	idConfig, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	if err := h.suscripcionService.Desuscribir(idConfig, idUsuario); err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la suscripción")
		return
	}

	c.Status(http.StatusNoContent)
}

// ListarPorConfig lista quién está suscrito a una configuración (Admin).
func (h *AlertaSuscripcionHandler) ListarPorConfig(c *gin.Context) {
	idConfig, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	suscripciones, err := h.suscripcionService.ListarPorConfig(idConfig)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las suscripciones")
		return
	}

	utils.Success(c, http.StatusOK, suscripciones)
}

// ListarMisSuscripciones lista las suscripciones del propio usuario autenticado.
func (h *AlertaSuscripcionHandler) ListarMisSuscripciones(c *gin.Context) {
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	suscripciones, err := h.suscripcionService.ListarPorUsuario(idUsuario)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener tus suscripciones")
		return
	}

	utils.Success(c, http.StatusOK, suscripciones)
}
