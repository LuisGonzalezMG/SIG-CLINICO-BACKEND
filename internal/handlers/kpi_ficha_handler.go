package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type KPIFichaHandler struct {
	fichaService *services.KPIFichaService
}

func NewKPIFichaHandler(fichaService *services.KPIFichaService) *KPIFichaHandler {
	return &KPIFichaHandler{fichaService: fichaService}
}

func (h *KPIFichaHandler) Obtener(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	ultimos := 0
	if ultimosStr := c.Query("ultimos"); ultimosStr != "" {
		value, err := strconv.Atoi(ultimosStr)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "ultimos inválido")
			return
		}
		ultimos = value
	}

	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	ficha, err := h.fichaService.Obtener(id, idUsuario, ultimos)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrSinPermisoVisibilidad):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la ficha del KPI")
		}
		return
	}

	utils.Success(c, http.StatusOK, ficha)
}
