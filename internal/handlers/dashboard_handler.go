package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) Consolidado(c *gin.Context) {
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	idCategoria, err := parseOptionalUint32Query(c, "id_categoria")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_categoria inválido")
		return
	}

	items, err := h.dashboardService.Consolidado(idUsuario, idCategoria)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el dashboard")
		return
	}

	utils.Success(c, http.StatusOK, items)
}
