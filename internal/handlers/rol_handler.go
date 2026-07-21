package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type RolHandler struct {
	rolService *services.RolService
}

func NewRolHandler(rolService *services.RolService) *RolHandler {
	return &RolHandler{rolService: rolService}
}

func (h *RolHandler) Create(c *gin.Context) {
	var req dto.CrearRolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	rol, err := h.rolService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrRolNombreDuplicado) {
			utils.Error(c, http.StatusConflict, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear el rol")
		return
	}

	utils.Success(c, http.StatusCreated, rol)
}

func (h *RolHandler) FindAll(c *gin.Context) {
	roles, err := h.rolService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los roles")
		return
	}
	utils.Success(c, http.StatusOK, roles)
}

func (h *RolHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	rol, err := h.rolService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrRolNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el rol")
		return
	}

	utils.Success(c, http.StatusOK, rol)
}

func (h *RolHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarRolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	rol, err := h.rolService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrRolNoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrRolNombreDuplicado):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar el rol")
		}
		return
	}

	utils.Success(c, http.StatusOK, rol)
}

func (h *RolHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.rolService.Delete(id); err != nil {
		if errors.Is(err, services.ErrRolNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar el rol")
		return
	}

	c.Status(http.StatusNoContent)
}
