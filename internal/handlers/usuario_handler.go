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

type UsuarioHandler struct {
	usuarioService *services.UsuarioService
}

func NewUsuarioHandler(usuarioService *services.UsuarioService) *UsuarioHandler {
	return &UsuarioHandler{usuarioService: usuarioService}
}

func (h *UsuarioHandler) Create(c *gin.Context) {
	var req dto.CrearUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	usuario, err := h.usuarioService.Create(req)
	if err != nil {
		if errors.Is(err, services.ErrCorreoDuplicado) {
			utils.Error(c, http.StatusConflict, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo crear el usuario")
		return
	}

	utils.Success(c, http.StatusCreated, usuario)
}

func (h *UsuarioHandler) FindAll(c *gin.Context) {
	usuarios, err := h.usuarioService.FindAll()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los usuarios")
		return
	}
	utils.Success(c, http.StatusOK, usuarios)
}

func (h *UsuarioHandler) FindByID(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	usuario, err := h.usuarioService.FindByID(id)
	if err != nil {
		if errors.Is(err, services.ErrUsuarioNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo obtener el usuario")
		return
	}

	utils.Success(c, http.StatusOK, usuario)
}

func (h *UsuarioHandler) Me(c *gin.Context) {
	id := c.MustGet(middleware.ContextUserIDKey).(uint32)

	usuario, err := h.usuarioService.FindByID(id)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "usuario no encontrado")
		return
	}

	utils.Success(c, http.StatusOK, usuario)
}

func (h *UsuarioHandler) Update(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActualizarUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	usuario, err := h.usuarioService.Update(id, req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUsuarioNoEncontrado):
			utils.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, services.ErrCorreoDuplicado):
			utils.Error(c, http.StatusConflict, err.Error())
		default:
			utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar el usuario")
		}
		return
	}

	utils.Success(c, http.StatusOK, usuario)
}

func (h *UsuarioHandler) SetActivo(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.ActivoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.usuarioService.SetActivo(id, req.Activo); err != nil {
		if errors.Is(err, services.ErrUsuarioNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo actualizar el estado del usuario")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"id_usuario": id, "activo": req.Activo})
}

func (h *UsuarioHandler) AsignarRol(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	var req dto.AsignarRolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.usuarioService.AsignarRol(id, req.IDRol); err != nil {
		if errors.Is(err, services.ErrUsuarioNoEncontrado) {
			utils.Error(c, http.StatusNotFound, err.Error())
			return
		}
		utils.Error(c, http.StatusInternalServerError, "no se pudo asignar el rol")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UsuarioHandler) RevocarRol(c *gin.Context) {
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

	if err := h.usuarioService.RevocarRol(id, idRol); err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudo revocar el rol")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UsuarioHandler) ListarRoles(c *gin.Context) {
	id, err := utils.ParseUint32Param(c, "id")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "id inválido")
		return
	}

	roles, err := h.usuarioService.ListarRoles(id)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "no se pudieron obtener los roles")
		return
	}

	utils.Success(c, http.StatusOK, roles)
}
