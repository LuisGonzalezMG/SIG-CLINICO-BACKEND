package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type ExportacionHandler struct {
	exportacionService *services.ExportacionService
}

func NewExportacionHandler(exportacionService *services.ExportacionService) *ExportacionHandler {
	return &ExportacionHandler{exportacionService: exportacionService}
}

func (h *ExportacionHandler) ExportarHistorialKPI(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	csv, err := h.exportacionService.ExportarHistorialKPI(id, idUsuario, c.Query("desde"), c.Query("hasta"))
	if err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrSinPermisoExportacion):
			utils.Error(c, http.StatusForbidden, err.Error())
		case errors.Is(err, services.ErrFechaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo generar la exportación")
		}
		return
	}

	c.Header("Content-Disposition", "attachment; filename=\""+csv.NombreArchivo+"\"")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", csv.Contenido)
}
