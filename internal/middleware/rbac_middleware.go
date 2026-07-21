package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/repositories"
	"backend/internal/utils"
)

// RequireRole exige que el usuario autenticado (ya validado por AuthMiddleware) tenga
// al menos uno de los roles indicados. Debe montarse después de AuthMiddleware.
func RequireRole(usuarioRolRepo repositories.UsuarioRolRepository, rolesPermitidos ...string) gin.HandlerFunc {
	permitidos := make(map[string]bool, len(rolesPermitidos))
	for _, r := range rolesPermitidos {
		permitidos[r] = true
	}

	return func(c *gin.Context) {
		idUsuario := c.MustGet(ContextUserIDKey).(uint32)

		roles, err := usuarioRolRepo.ListRolesByUsuario(idUsuario)
		if err != nil {
			utils.Error(c, http.StatusInternalServerError, "no se pudo verificar el rol del usuario")
			c.Abort()
			return
		}

		for _, rol := range roles {
			if permitidos[rol.NombreRol] {
				c.Next()
				return
			}
		}

		utils.Error(c, http.StatusForbidden, "no tienes permiso para realizar esta acción")
		c.Abort()
	}
}
