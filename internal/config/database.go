package config

import (
	"log"
	"strconv"

	oracle "github.com/godoes/gorm-oracle"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDatabase(cfg *Config) *gorm.DB {
	port, err := strconv.Atoi(cfg.DBPort)
	if err != nil {
		log.Fatalf("DB_PORT inválido: %v", err)
	}

	dsn := oracle.BuildUrl(cfg.DBHost, port, cfg.DBService, cfg.DBUser, cfg.DBPassword, nil)

	dialector := oracle.New(oracle.Config{
		DSN:                 dsn,
		IgnoreCase:          false,
		NamingCaseSensitive: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{
		SkipDefaultTransaction: true,
		// La generación automática de FKs del driver de Oracle es poco confiable con PKs
		// compuestas (ver internal/config/constraints.go, donde se crean explícitamente).
		DisableForeignKeyConstraintWhenMigrating: true,
		PrepareStmt:                              false,
		Logger:                                   logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("error al conectar con la base de datos: %v", err)
	}

	log.Println("conexión a la base de datos establecida correctamente")
	return db
}
