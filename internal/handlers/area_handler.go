package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type AreaHandler struct {
	areaService *services.AreaService
}

func NewAreaHandler(areaService *services.AreaService) *AreaHandler {
	return &AreaHandler{areaService: areaService}
}

func (h *AreaHandler) Create(c *gin.Context) {
	var req dto.CrearAreaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	area, err := h.areaService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrReferenciaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear el área")
		return
	}

	utils.Success(c, http.StatusCreated, area)
}

func (h *AreaHandler) FindAll(c *gin.Context) {
	areas, err := h.areaService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las áreas")
		return
	}
	utils.Success(c, http.StatusOK, areas)
}

func (h *AreaHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	area, err := h.areaService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrAreaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el área")
		return
	}

	utils.Success(c, http.StatusOK, area)
}

func (h *AreaHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarAreaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	area, err := h.areaService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrAreaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar el área")
		}
		return
	}

	utils.Success(c, http.StatusOK, area)
}

func (h *AreaHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.areaService.Delete(id); err != nil {
		if errors.Is(err, services.ErrAreaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar el área")
		return
	}

	c.Status(http.StatusNoContent)
}
