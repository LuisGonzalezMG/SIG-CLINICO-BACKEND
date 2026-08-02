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

type AlertaGeneradaHandler struct {
	alertaService *services.AlertaGeneradaService
}

func NewAlertaGeneradaHandler(alertaService *services.AlertaGeneradaService) *AlertaGeneradaHandler {
	return &AlertaGeneradaHandler{alertaService: alertaService}
}

func (h *AlertaGeneradaHandler) FindAll(c *gin.Context) {
	var idConfigAlerta *uint32
	if idStr := c.Query("config_alerta_id"); idStr != "" {
		value, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "config_alerta_id inválido")
			return
		}
		v := uint32(value)
		idConfigAlerta = &v
	}

	var reconocida *bool
	if reconocidaStr := c.Query("reconocida"); reconocidaStr != "" {
		value, err := strconv.ParseBool(reconocidaStr)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "reconocida inválido, se espera true o false")
			return
		}
		reconocida = &value
	}

	var idUsuarioSuscrito *uint32
	if miasStr := c.Query("mias"); miasStr != "" {
		mias, err := strconv.ParseBool(miasStr)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "mias inválido, se espera true o false")
			return
		}
		if mias {
			idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)
			idUsuarioSuscrito = &idUsuario
		}
	}

	alertas, err := h.alertaService.FindAll(idConfigAlerta, reconocida, idUsuarioSuscrito)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener las alertas")
		return
	}

	utils.Success(c, http.StatusOK, alertas)
}

func (h *AlertaGeneradaHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint64Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	alerta, err := h.alertaService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrAlertaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener la alerta")
		return
	}

	utils.Success(c, http.StatusOK, alerta)
}

func (h *AlertaGeneradaHandler) Reconocer(c *gin.Context) {
	id, err := utils.ParseUint64Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ReconocerAlertaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	alerta, err := h.alertaService.Reconocer(id, idUsuario, req.Nota)
	if err != nil {
		if errors.Is(err, services.ErrAlertaNoEncontrada) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo reconocer la alerta")
		return
	}

	utils.Success(c, http.StatusOK, alerta)
}

func (h *AlertaGeneradaHandler) Evaluar(c *gin.Context) {
	alertas, err := h.alertaService.Evaluar()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo evaluar las alertas")
		return
	}

	utils.Success(c, http.StatusCreated, alertas)
}
