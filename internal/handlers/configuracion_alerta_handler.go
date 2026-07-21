package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
)

type ConfiguracionAlertaHandler struct {
	configService *services.ConfiguracionAlertaService
}

func NewConfiguracionAlertaHandler(configService *services.ConfiguracionAlertaService) *ConfiguracionAlertaHandler {
	return &ConfiguracionAlertaHandler{configService: configService}
}

func (h *ConfiguracionAlertaHandler) Create(c *gin.Context) {
	var req dto.CrearConfiguracionAlertaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	config, err := h.configService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrReferenciaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear la configuración de alerta")
		return
	}

	utils.Success(c, http.StatusCreated, config)
}

func (h *ConfiguracionAlertaHandler) FindAll(c *gin.Context) {
	configs, err := h.configService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las configuraciones de alerta")
		return
	}
	utils.Success(c, http.StatusOK, configs)
}

func (h *ConfiguracionAlertaHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	config, err := h.configService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrConfiguracionAlertaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la configuración de alerta")
		return
	}

	utils.Success(c, http.StatusOK, config)
}

func (h *ConfiguracionAlertaHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarConfiguracionAlertaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	config, err := h.configService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrConfiguracionAlertaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar la configuración de alerta")
		}
		return
	}

	utils.Success(c, http.StatusOK, config)
}

func (h *ConfiguracionAlertaHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.configService.Delete(id); err != nil {
		switch {
		case errors.Is(err, services.ErrConfiguracionAlertaNoEncontrada):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrTieneDependencias):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar la configuración de alerta")
		}
		return
	}

	c.Status(http.StatusNoContent)
}
