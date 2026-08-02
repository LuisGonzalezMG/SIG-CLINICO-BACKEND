package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"
)

type KPIHandler struct {
	kpiService *services.KPIService
}

func NewKPIHandler(kpiService *services.KPIService) *KPIHandler {
	return &KPIHandler{kpiService: kpiService}
}

func (h *KPIHandler) Create(c *gin.Context) {
	var req dto.CrearKPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	kpi, err := h.kpiService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrReferenciaInvalida) {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear el KPI")
		return
	}

	utils.Success(c, http.StatusCreated, kpi)
}

func (h *KPIHandler) FindAll(c *gin.Context) {
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	kpis, err := h.kpiService.FindAll(idUsuario)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los KPIs")
		return
	}
	utils.Success(c, http.StatusOK, kpis)
}

func (h *KPIHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}
	idUsuario := c.MustGet(middleware.ContextUserIDKey).(uint32)

	kpi, err := h.kpiService.FindByID(id, idUsuario)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrSinPermisoVisibilidad):
			utils.Error(c, http.StatusForbidden, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el KPI")
		}
		return
	}

	utils.Success(c, http.StatusOK, kpi)
}

func (h *KPIHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarKPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	kpi, err := h.kpiService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar el KPI")
		}
		return
	}

	utils.Success(c, http.StatusOK, kpi)
}

func (h *KPIHandler) Delete(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.kpiService.Delete(id); err != nil {
		if errors.Is(err, services.ErrKPINoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo eliminar el KPI")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *KPIHandler) ListarPermisos(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	permisos, err := h.kpiService.ListarPermisos(id)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los permisos")
		return
	}

	utils.Success(c, http.StatusOK, permisos)
}

func (h *KPIHandler) AsignarPermisoRol(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	idRol, err := utils.ParseUint32Param(c, "idRol")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_rol inválido")
		return
	}

	var req dto.AsignarPermisoRolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.kpiService.AsignarPermisoRol(id, idRol, req); err != nil {
		switch {
		case errors.Is(err, services.ErrKPINoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrReferenciaInvalida):
			utils.Error(c, http.StatusBadRequest, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo asignar el permiso")
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *KPIHandler) RevocarPermisoRol(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	idRol, err := utils.ParseUint32Param(c, "idRol")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id_rol inválido")
		return
	}

	if err := h.kpiService.RevocarPermisoRol(id, idRol); err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo revocar el permiso")
		return
	}

	c.Status(http.StatusNoContent)
}
