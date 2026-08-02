package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type MetaPeriodicaHandler struct {
	metaService *services.MetaPeriodicaService
}

func NewMetaPeriodicaHandler(metaService *services.MetaPeriodicaService) *MetaPeriodicaHandler {
	return &MetaPeriodicaHandler{metaService: metaService}
}

func (h *MetaPeriodicaHandler) Create(c *gin.Context) {
	var req dto.CrearMetaPeriodicaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	meta, err := h.metaService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrReferenciaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la meta periódica")
		return
	}

	utils.Success(c, http.StatusCreated, meta)
}

func (h *MetaPeriodicaHandler) FindAll(c *gin.Context) {
	idKPI, err := parseOptionalUint32Query(c, "id_kpi")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_kpi inválido")
		return
	}

	metas, err := h.metaService.FindAll(idKPI)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las metas periódicas")
		return
	}
	utils.Success(c, http.StatusOK, metas)
}

func (h *MetaPeriodicaHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	meta, err := h.metaService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrMetaPeriodicaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la meta periódica")
		return
	}

	utils.Success(c, http.StatusOK, meta)
}

func (h *MetaPeriodicaHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarMetaPeriodicaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	meta, err := h.metaService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrMetaPeriodicaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar la meta periódica")
		}
		return
	}

	utils.Success(c, http.StatusOK, meta)
}

func (h *MetaPeriodicaHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.metaService.Delete(id); err != nil {
		if errors.Is(err, services.ErrMetaPeriodicaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la meta periódica")
		return
	}

	c.Status(http.StatusNoContent)
}
