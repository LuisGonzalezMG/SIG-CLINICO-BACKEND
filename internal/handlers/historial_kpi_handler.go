package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type HistorialKPIHandler struct {
	historialService *services.HistorialKPIService
}

func NewHistorialKPIHandler(historialService *services.HistorialKPIService) *HistorialKPIHandler {
	return &HistorialKPIHandler{historialService: historialService}
}

func (h *HistorialKPIHandler) Create(c *gin.Context) {
	var req dto.CrearHistorialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	registro, err := h.historialService.Create(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrFechaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo crear el registro de historial")
		}
		return
	}

	utils.Success(c, http.StatusCreated, registro)
}

func (h *HistorialKPIHandler) FindAll(c *gin.Context) {
	var idKPI *uint32
	if idKPIStr := c.Query("id_kpi"); idKPIStr != "" {
		value, err := strconv.ParseUint(idKPIStr, 10, 32)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "id_kpi inválido")
			return
		}
		v := uint32(value)
		idKPI = &v
	}

	registros, err := h.historialService.FindAll(idKPI, c.Query("desde"), c.Query("hasta"))
	if err != nil {
		if errors.Is(err, services.ErrFechaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el historial")
		return
	}

	utils.Success(c, http.StatusOK, registros)
}

func (h *HistorialKPIHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint64Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	registro, err := h.historialService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrHistorialNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el registro de historial")
		return
	}

	utils.Success(c, http.StatusOK, registro)
}

func (h *HistorialKPIHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint64Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.historialService.Delete(id); err != nil {
		switch {
		case errors.Is(err, services.ErrHistorialNoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrTieneDependencias):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar el registro de historial")
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *HistorialKPIHandler) GenerarSintetico(c *gin.Context) {
	var req dto.GenerarHistorialSinteticoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	registros, err := h.historialService.GenerarSintetico(req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrFechaInvalida),
			errors.Is(err, services.ErrRangoFechasInvalido),
			errors.Is(err, services.ErrRangoValorInvalido),
			errors.Is(err, services.ErrRangoDemasiadoAmplio):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo generar el historial sintético")
		}
		return
	}

	utils.Success(c, http.StatusCreated, registros)
}
