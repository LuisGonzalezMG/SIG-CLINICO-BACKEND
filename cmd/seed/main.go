package main

import (
	"errors"
	"log"
	"os"
	"time"

	"gorm.io/gorm"

	"backend/internal/config"
	"backend/internal/models"
	"backend/internal/repositories"
	"backend/internal/utils"
)

// catalogoRoles es el catálogo institucional de roles del documento formal del proyecto
// (sección 5.2.1). Se crean todos aquí porque no hay otra forma de darlos de alta: crear
// roles requiere estar autenticado como Administrador del Sistema.
var catalogoRoles = []struct {
	Nombre      string
	Descripcion string
}{
	{models.RolAdministradorSistema, "Acceso total: gestiona usuarios, roles, catálogo de KPIs y configuración del sistema"},
	{models.RolDirectorGeneral, "Acceso de lectura a todos los módulos"},
	{models.RolJefeDepartamental, "Acceso de lectura restringido a los KPIs y reportes de su área"},
	{models.RolAnalistaFinanciero, "Acceso al módulo financiero y de reportes con filtros financieros"},
}

// Crea el catálogo de roles y un usuario administrador inicial si todavía no existen.
// Es el único punto de entrada para tener el primer usuario, ya que /api/v1/usuarios
// y /api/v1/roles requieren estar autenticado.
func main() {
	cfg := config.Load()
	db := config.ConnectDatabase(cfg)

	rolRepo := repositories.NewRolRepository(db)
	usuarioRepo := repositories.NewUsuarioRepository(db)
	usuarioRolRepo := repositories.NewUsuarioRolRepository(db)

	var rolAdmin *models.Rol
	for _, def := range catalogoRoles {
		rol, err := rolRepo.FindByName(def.Nombre)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Fatalf("error al buscar el rol %q: %v", def.Nombre, err)
			}
			rol = &models.Rol{NombreRol: def.Nombre, Descripcion: def.Descripcion}
			if err := rolRepo.Create(rol); err != nil {
				log.Fatalf("error al crear el rol %q: %v", def.Nombre, err)
			}
			log.Printf("rol %q creado (id_rol=%d)", def.Nombre, rol.IDRol)
		} else {
			log.Printf("rol %q ya existía (id_rol=%d)", def.Nombre, rol.IDRol)
		}
		if def.Nombre == models.RolAdministradorSistema {
			rolAdmin = rol
		}
	}

	email := getEnv("SEED_ADMIN_EMAIL", "admin@sigclinica.local")
	password := getEnv("SEED_ADMIN_PASSWORD", "Admin123456")

	usuario, err := usuarioRepo.FindByEmail(email)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("error al buscar el usuario administrador: %v", err)
		}

		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			log.Fatalf("error al hashear la contraseña: %v", err)
		}

		// El secreto MFA no se genera aquí: se enrola solo, en el primer login
		// (POST /auth/login lo genera y lo devuelve como mfa_otpauth_url).
		usuario = &models.Usuario{
			Nombre:            "Admin",
			Apellido:          "Sistema",
			CorreoElectronico: email,
			HashContrasena:    hashedPassword,
			Activo:            true,
			FechaCreacion:     time.Now(),
		}
		if err := usuarioRepo.Create(usuario); err != nil {
			log.Fatalf("error al crear el usuario administrador: %v", err)
		}
		log.Printf("usuario administrador creado: %s / %s (CAMBIA la contraseña luego)", email, password)
		log.Println("el MFA se configura en el primer login: POST /auth/login te devolverá mfa_otpauth_url para escanear")
	} else {
		log.Printf("usuario administrador ya existía: %s", email)
	}

	roles, err := usuarioRolRepo.ListRolesByUsuario(usuario.IDUsuario)
	if err != nil {
		log.Fatalf("error al listar roles del usuario: %v", err)
	}

	yaTieneRol := false
	for _, r := range roles {
		if r.IDRol == rolAdmin.IDRol {
			yaTieneRol = true
			break
		}
	}

	if !yaTieneRol {
		if err := usuarioRolRepo.Assign(usuario.IDUsuario, rolAdmin.IDRol); err != nil {
			log.Fatalf("error al asignar el rol administrador: %v", err)
		}
		log.Printf("rol %q asignado al usuario administrador", models.RolAdministradorSistema)
	} else {
		log.Println("el usuario administrador ya tenía el rol asignado")
	}

	log.Println("seed completado correctamente")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
