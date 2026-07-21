package models

// Catálogo de roles institucionales definido en el documento formal del proyecto
// (sección 5.2.1, Control de Acceso Basado en Roles). Se usan como constantes en vez
// de repetir los literales en cmd/seed y en el middleware de autorización.
const (
	RolAdministradorSistema = "Administrador del Sistema"
	RolDirectorGeneral      = "Director General"
	RolJefeDepartamental    = "Jefe Departamental"
	RolAnalistaFinanciero   = "Analista Financiero"
)
