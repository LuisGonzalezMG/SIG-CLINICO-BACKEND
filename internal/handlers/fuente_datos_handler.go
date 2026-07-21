package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type FuenteDatosHandler struct {
	fuenteService *services.FuenteDatosService
}

func NewFuenteDatosHandler(fuenteService *services.FuenteDatosService) *FuenteDatosHandler {
	return &FuenteDatosHandler{fuenteService: fuenteService}
}

func (h *FuenteDatosHandler) Create(c *gin.Context) {
	var req dto.CrearFuenteDatosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	fuente, err := h.fuenteService.Create(req)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la fuente de datos")
		return
	}

	utils.Success(c, http.StatusCreated, fuente)
}

func (h *FuenteDatosHandler) FindAll(c *gin.Context) {
	fuentes, err := h.fuenteService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las fuentes de datos")
		return
	}
	utils.Success(c, http.StatusOK, fuentes)
}

func (h *FuenteDatosHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	fuente, err := h.fuenteService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrFuenteNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la fuente de datos")
		return
	}

	utils.Success(c, http.StatusOK, fuente)
}

func (h *FuenteDatosHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarFuenteDatosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	fuente, err := h.fuenteService.Update(id, req)
	if err != nil {
		if errors.Is(err, services.ErrFuenteNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar la fuente de datos")
		return
	}

	utils.Success(c, http.StatusOK, fuente)
}

func (h *FuenteDatosHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.fuenteService.Delete(id); err != nil {
		if errors.Is(err, services.ErrFuenteNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la fuente de datos")
		return
	}

	c.Status(http.StatusNoContent)
}
