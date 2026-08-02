package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"backend/internal/config"
	"backend/internal/handlers"
	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repositories"
	"backend/internal/services"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	rolRepo := repositories.NewRolRepository(db)
	usuarioRepo := repositories.NewUsuarioRepository(db)
	usuarioRolRepo := repositories.NewUsuarioRolRepository(db)
	sesionRepo := repositories.NewSesionRepository(db)
	areaRepo := repositories.NewAreaRepository(db)
	categoriaKPIRepo := repositories.NewCategoriaKPIRepository(db)
	fuenteDatosRepo := repositories.NewFuenteDatosRepository(db)
	kpiRepo := repositories.NewKPIRepository(db)
	kpiPermisoRolRepo := repositories.NewKPIPermisoRolRepository(db)
	historialKPIRepo := repositories.NewHistorialKPIRepository(db)
	configAlertaRepo := repositories.NewConfiguracionAlertaRepository(db)
	alertaSuscripcionRepo := repositories.NewAlertaSuscripcionRepository(db)
	alertaGeneradaRepo := repositories.NewAlertaGeneradaRepository(db)
	plantillaReporteRepo := repositories.NewPlantillaReporteRepository(db)
	reporteGeneradoRepo := repositories.NewReporteGeneradoRepository(db)
	metaPeriodicaRepo := repositories.NewMetaPeriodicaRepository(db)
	preferenciaDashboardRepo := repositories.NewPreferenciaDashboardRepository(db)

	rolService := services.NewRolService(rolRepo)
	usuarioService := services.NewUsuarioService(usuarioRepo, usuarioRolRepo)
	authService := services.NewAuthService(usuarioRepo, sesionRepo, cfg.JWTSecret, cfg.JWTExpirationMinutes)
	areaService := services.NewAreaService(areaRepo)
	categoriaKPIService := services.NewCategoriaKPIService(categoriaKPIRepo)
	fuenteDatosService := services.NewFuenteDatosService(fuenteDatosRepo)
	kpiService := services.NewKPIService(kpiRepo, kpiPermisoRolRepo, usuarioRolRepo)
	historialKPIService := services.NewHistorialKPIService(historialKPIRepo, kpiRepo)
	configAlertaService := services.NewConfiguracionAlertaService(configAlertaRepo)
	alertaSuscripcionService := services.NewAlertaSuscripcionService(alertaSuscripcionRepo, configAlertaRepo)
	alertaGeneradaService := services.NewAlertaGeneradaService(alertaGeneradaRepo, configAlertaRepo, historialKPIRepo)
	plantillaReporteService := services.NewPlantillaReporteService(plantillaReporteRepo)
	reporteGeneradoService := services.NewReporteGeneradoService(reporteGeneradoRepo, plantillaReporteRepo, kpiService, historialKPIRepo, configAlertaRepo, alertaGeneradaRepo)
	metaPeriodicaService := services.NewMetaPeriodicaService(metaPeriodicaRepo)
	kpiFichaService := services.NewKPIFichaService(kpiService, metaPeriodicaRepo, historialKPIRepo, areaRepo, usuarioRepo)
	preferenciaDashboardService := services.NewPreferenciaDashboardService(preferenciaDashboardRepo)
	dashboardService := services.NewDashboardService(kpiService, areaRepo, categoriaKPIRepo, historialKPIRepo, metaPeriodicaRepo, configAlertaRepo, alertaGeneradaRepo)
	exportacionService := services.NewExportacionService(kpiService, kpiRepo, historialKPIRepo)

	rolHandler := handlers.NewRolHandler(rolService)
	usuarioHandler := handlers.NewUsuarioHandler(usuarioService)
	authHandler := handlers.NewAuthHandler(authService)
	areaHandler := handlers.NewAreaHandler(areaService)
	categoriaKPIHandler := handlers.NewCategoriaKPIHandler(categoriaKPIService)
	fuenteDatosHandler := handlers.NewFuenteDatosHandler(fuenteDatosService)
	kpiHandler := handlers.NewKPIHandler(kpiService)
	historialKPIHandler := handlers.NewHistorialKPIHandler(historialKPIService)
	configAlertaHandler := handlers.NewConfiguracionAlertaHandler(configAlertaService)
	alertaSuscripcionHandler := handlers.NewAlertaSuscripcionHandler(alertaSuscripcionService)
	alertaGeneradaHandler := handlers.NewAlertaGeneradaHandler(alertaGeneradaService)
	plantillaReporteHandler := handlers.NewPlantillaReporteHandler(plantillaReporteService)
	reporteGeneradoHandler := handlers.NewReporteGeneradoHandler(reporteGeneradoService)
	metaPeriodicaHandler := handlers.NewMetaPeriodicaHandler(metaPeriodicaService)
	kpiFichaHandler := handlers.NewKPIFichaHandler(kpiFichaService)
	preferenciaDashboardHandler := handlers.NewPreferenciaDashboardHandler(preferenciaDashboardService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	exportacionHandler := handlers.NewExportacionHandler(exportacionService)

	api := router.Group("/api/v1")

	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/login/verify-mfa", authHandler.VerifyMFA)

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.POST("/auth/logout", authHandler.Logout)

		protected.GET("/usuarios/me", usuarioHandler.Me)
		protected.GET("/usuarios", usuarioHandler.FindAll)
		protected.GET("/usuarios/:id", usuarioHandler.FindByID)
		protected.GET("/usuarios/:id/roles", usuarioHandler.ListarRoles)
		protected.GET("/roles", rolHandler.FindAll)
		protected.GET("/roles/:id", rolHandler.FindByID)

		protected.GET("/areas", areaHandler.FindAll)
		protected.GET("/areas/:id", areaHandler.FindByID)
		protected.GET("/categorias-kpi", categoriaKPIHandler.FindAll)
		protected.GET("/categorias-kpi/:id", categoriaKPIHandler.FindByID)
		protected.GET("/fuentes-datos", fuenteDatosHandler.FindAll)
		protected.GET("/fuentes-datos/:id", fuenteDatosHandler.FindByID)
		protected.GET("/kpis", kpiHandler.FindAll)
		protected.GET("/kpis/:id", kpiHandler.FindByID)
		protected.GET("/kpis/:id/permisos", kpiHandler.ListarPermisos)
		protected.GET("/kpis/:id/ficha", kpiFichaHandler.Obtener)
		protected.GET("/kpis/:id/exportar-historial", exportacionHandler.ExportarHistorialKPI)
		protected.GET("/metas-periodicas", metaPeriodicaHandler.FindAll)
		protected.GET("/metas-periodicas/:id", metaPeriodicaHandler.FindByID)

		protected.GET("/dashboard", dashboardHandler.Consolidado)
		protected.GET("/usuarios/me/preferencias-dashboard", preferenciaDashboardHandler.Obtener)
		protected.PUT("/usuarios/me/preferencias-dashboard", preferenciaDashboardHandler.Guardar)
		protected.GET("/historial-kpi", historialKPIHandler.FindAll)
		protected.GET("/historial-kpi/:id", historialKPIHandler.FindByID)

		protected.GET("/configuraciones-alerta", configAlertaHandler.FindAll)
		protected.GET("/configuraciones-alerta/:id", configAlertaHandler.FindByID)
		protected.POST("/configuraciones-alerta/:id/suscripciones", alertaSuscripcionHandler.Suscribir)
		protected.DELETE("/configuraciones-alerta/:id/suscripciones", alertaSuscripcionHandler.Desuscribir)
		protected.GET("/usuarios/me/suscripciones-alerta", alertaSuscripcionHandler.ListarMisSuscripciones)

		protected.GET("/alertas", alertaGeneradaHandler.FindAll)
		protected.GET("/alertas/:id", alertaGeneradaHandler.FindByID)
		protected.PATCH("/alertas/:id/reconocer", alertaGeneradaHandler.Reconocer)

		protected.GET("/plantillas-reporte", plantillaReporteHandler.FindAll)
		protected.GET("/plantillas-reporte/:id", plantillaReporteHandler.FindByID)
		protected.GET("/reportes", reporteGeneradoHandler.FindAll)
		protected.GET("/reportes/:id", reporteGeneradoHandler.FindByID)
		protected.POST("/reportes", reporteGeneradoHandler.Generar)

		// Gestión de usuarios, roles y catálogo analítico: solo Administrador del Sistema
		// (RBAC, doc. 5.2.1 — "gestiona ... catálogo de KPIs y configuración del sistema").
		admin := protected.Group("")
		admin.Use(middleware.RequireRole(usuarioRolRepo, models.RolAdministradorSistema))
		{
			admin.POST("/usuarios", usuarioHandler.Create)
			admin.PUT("/usuarios/:id", usuarioHandler.Update)
			admin.PATCH("/usuarios/:id/activo", usuarioHandler.SetActivo)
			admin.POST("/usuarios/:id/roles", usuarioHandler.AsignarRol)
			admin.DELETE("/usuarios/:id/roles/:idRol", usuarioHandler.RevocarRol)

			admin.POST("/roles", rolHandler.Create)
			admin.PUT("/roles/:id", rolHandler.Update)
			admin.DELETE("/roles/:id", rolHandler.Delete)

			admin.POST("/areas", areaHandler.Create)
			admin.PUT("/areas/:id", areaHandler.Update)
			admin.DELETE("/areas/:id", areaHandler.Delete)

			admin.POST("/categorias-kpi", categoriaKPIHandler.Create)
			admin.PUT("/categorias-kpi/:id", categoriaKPIHandler.Update)
			admin.DELETE("/categorias-kpi/:id", categoriaKPIHandler.Delete)

			admin.POST("/fuentes-datos", fuenteDatosHandler.Create)
			admin.PUT("/fuentes-datos/:id", fuenteDatosHandler.Update)
			admin.DELETE("/fuentes-datos/:id", fuenteDatosHandler.Delete)

			admin.POST("/kpis", kpiHandler.Create)
			admin.PUT("/kpis/:id", kpiHandler.Update)
			admin.DELETE("/kpis/:id", kpiHandler.Delete)
			admin.PUT("/kpis/:id/permisos/:idRol", kpiHandler.AsignarPermisoRol)
			admin.DELETE("/kpis/:id/permisos/:idRol", kpiHandler.RevocarPermisoRol)

			admin.POST("/metas-periodicas", metaPeriodicaHandler.Create)
			admin.PUT("/metas-periodicas/:id", metaPeriodicaHandler.Update)
			admin.DELETE("/metas-periodicas/:id", metaPeriodicaHandler.Delete)

			admin.POST("/historial-kpi", historialKPIHandler.Create)
			admin.DELETE("/historial-kpi/:id", historialKPIHandler.Delete)
			admin.POST("/historial-kpi/generar-sintetico", historialKPIHandler.GenerarSintetico)

			admin.POST("/configuraciones-alerta", configAlertaHandler.Create)
			admin.PUT("/configuraciones-alerta/:id", configAlertaHandler.Update)
			admin.DELETE("/configuraciones-alerta/:id", configAlertaHandler.Delete)
			admin.GET("/configuraciones-alerta/:id/suscripciones", alertaSuscripcionHandler.ListarPorConfig)

			admin.POST("/alertas/evaluar", alertaGeneradaHandler.Evaluar)

			admin.POST("/plantillas-reporte", plantillaReporteHandler.Create)
			admin.PUT("/plantillas-reporte/:id", plantillaReporteHandler.Update)
			admin.DELETE("/plantillas-reporte/:id", plantillaReporteHandler.Delete)
		}
	}

	return router
}
