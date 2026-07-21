package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type CategoriaKPIHandler struct {
	categoriaService *services.CategoriaKPIService
}

func NewCategoriaKPIHandler(categoriaService *services.CategoriaKPIService) *CategoriaKPIHandler {
	return &CategoriaKPIHandler{categoriaService: categoriaService}
}

func (h *CategoriaKPIHandler) Create(c *gin.Context) {
	var req dto.CrearCategoriaKPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	categoria, err := h.categoriaService.Create(req)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la categoría")
		return
	}

	utils.Success(c, http.StatusCreated, categoria)
}

func (h *CategoriaKPIHandler) FindAll(c *gin.Context) {
	categorias, err := h.categoriaService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las categorías")
		return
	}
	utils.Success(c, http.StatusOK, categorias)
}

func (h *CategoriaKPIHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	categoria, err := h.categoriaService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrCategoriaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la categoría")
		return
	}

	utils.Success(c, http.StatusOK, categoria)
}

func (h *CategoriaKPIHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarCategoriaKPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	categoria, err := h.categoriaService.Update(id, req)
	if err != nil {
		if errors.Is(err, services.ErrCategoriaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar la categoría")
		return
	}

	utils.Success(c, http.StatusOK, categoria)
}

func (h *CategoriaKPIHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.categoriaService.Delete(id); err != nil {
		if errors.Is(err, services.ErrCategoriaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la categoría")
		return
	}

	c.Status(http.StatusNoContent)
}
