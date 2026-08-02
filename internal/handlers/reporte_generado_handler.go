package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type ReporteGeneradoHandler struct {
	reporteService *services.ReporteGeneradoService
}

func NewReporteGeneradoHandler(reporteService *services.ReporteGeneradoService) *ReporteGeneradoHandler {
	return &ReporteGeneradoHandler{reporteService: reporteService}
}

func (h *ReporteGeneradoHandler) FindAll(c *gin.Context) {
	idPlantilla, err := parseOptionalUint32Query(c, "id_plantilla")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_plantilla inválido")
		return
	}
	idUsuario, err := parseOptionalUint32Query(c, "id_usuario")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_usuario inválido")
		return
	}

	reportes, err := h.reporteService.FindAll(idPlantilla, idUsuario)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los reportes")
		return
	}

	utils.Success(c, http.StatusOK, reportes)
}

func (h *ReporteGeneradoHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint64Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	reporte, err := h.reporteService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrReporteNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el reporte")
		return
	}

	utils.Success(c, http.StatusOK, reporte)
}

func (h *ReporteGeneradoHandler) Generar(c *gin.Context) {
	var req dto.GenerarReporteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	reporte, err := h.reporteService.Generar(req, idUsuario)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPlantillaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrFechaInvalida),
			errors.Is(err, services.ErrPeriodoInvalido),
			errors.Is(err, services.ErrPlantillaInactiva),
			errors.Is(err, services.ErrFormatoRequerido),
			errors.Is(err, services.ErrFormatoNoPermitido):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo generar el reporte")
		}
		return
	}

	utils.Success(c, http.StatusCreated, reporte)
}

func parseOptionalUint32Query(c *gin.Context, name string) (*uint32, error) {
	raw := c.Query(name)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return nil, err
	}
	v := uint32(value)
	return &v, nil
}
