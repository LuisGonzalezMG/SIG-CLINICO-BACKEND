package main

import (
	"log"

	"backend/internal/config"
	"backend/internal/models"
)

func main() {
	cfg := config.Load()
	db := config.ConnectDatabase(cfg)

	// Orden de dependencia por FK: padres antes que hijos.
	err := db.AutoMigrate(
		// Módulo 1: Seguridad y Accesos
		&models.Rol{},
		&models.Usuario{},
		&models.UsuarioRol{},
		&models.Sesion{},

		// Módulo 2: Definición Analítica (Dimensiones)
		&models.FuenteDatos{},
		&models.Area{},
		&models.CategoriaKPI{},
		&models.KPI{},
		&models.KPIPermisoRol{},
		&models.MetaPeriodica{},

		// Módulo 3: Transaccional Analítico (Hechos)
		&models.HistorialKPI{},

		// Módulo 4: Alertas Gerenciales
		&models.ConfiguracionAlerta{},
		&models.AlertaSuscripcion{},
		&models.AlertaGenerada{},

		// Módulo 5: Reportes Ejecutivos
		&models.PlantillaReporte{},
		&models.ReporteGenerado{},

		// Fase C: Dashboard (CU-01/CU-02) — entidad nueva, fuera del modelo E-R original
		&models.PreferenciaDashboard{},
	)
	if err != nil {
		log.Fatalf("error al ejecutar la migración: %v", err)
	}

	if err := config.ApplyForeignKeys(db); err != nil {
		log.Fatalf("error al crear las llaves foráneas: %v", err)
	}

	log.Println("migración completada correctamente")
}
