package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type PlantillaReporteHandler struct {
	plantillaService *services.PlantillaReporteService
}

func NewPlantillaReporteHandler(plantillaService *services.PlantillaReporteService) *PlantillaReporteHandler {
	return &PlantillaReporteHandler{plantillaService: plantillaService}
}

func (h *PlantillaReporteHandler) Create(c *gin.Context) {
	var req dto.CrearPlantillaReporteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	plantilla, err := h.plantillaService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrReferenciaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la plantilla de reporte")
		return
	}

	utils.Success(c, http.StatusCreated, plantilla)
}

func (h *PlantillaReporteHandler) FindAll(c *gin.Context) {
	plantillas, err := h.plantillaService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las plantillas de reporte")
		return
	}
	utils.Success(c, http.StatusOK, plantillas)
}

func (h *PlantillaReporteHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	plantilla, err := h.plantillaService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrPlantillaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la plantilla de reporte")
		return
	}

	utils.Success(c, http.StatusOK, plantilla)
}

func (h *PlantillaReporteHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarPlantillaReporteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	plantilla, err := h.plantillaService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPlantillaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar la plantilla de reporte")
		}
		return
	}

	utils.Success(c, http.StatusOK, plantilla)
}

func (h *PlantillaReporteHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.plantillaService.Delete(id); err != nil {
		switch {
		case errors.Is(err, services.ErrPlantillaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrTieneDependencias):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la plantilla de reporte")
		}
		return
	}

	c.Status(http.StatusNoContent)
}
