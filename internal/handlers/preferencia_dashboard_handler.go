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

type PreferenciaDashboardHandler struct {
	prefService *services.PreferenciaDashboardService
}

func NewPreferenciaDashboardHandler(prefService *services.PreferenciaDashboardService) *PreferenciaDashboardHandler {
	return &PreferenciaDashboardHandler{prefService: prefService}
}

func (h *PreferenciaDashboardHandler) Obtener(c *gin.Context) {
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	pref, err := h.prefService.Obtener(idUsuario)
	if err != nil {
		if errors.Is(err, services.ErrPreferenciasNoEncontradas) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las preferencias del dashboard")
		return
	}

	utils.Success(c, http.StatusOK, pref)
}

func (h *PreferenciaDashboardHandler) Guardar(c *gin.Context) {
	var req dto.GuardarPreferenciasDashboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	pref, err := h.prefService.Guardar(idUsuario, req)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron guardar las preferencias del dashboard")
		return
	}

	utils.Success(c, http.StatusOK, pref)
}
