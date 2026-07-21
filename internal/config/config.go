package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName    string
	AppEnv     string
	ServerPort string
	GinMode    string

	DBHost     string
	DBPort     string
	DBService  string
	DBUser     string
	DBPassword string

	JWTSecret            string
	JWTExpirationMinutes int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("no se encontró archivo .env, usando variables de entorno del sistema")
	}

	appEnv := getEnv("APP_ENV", "development")
	ginMode := "debug"
	if appEnv == "production" {
		ginMode = "release"
	}

	// 15 minutos: requisito de seguridad del documento formal del proyecto.
	expMinutes, err := strconv.Atoi(getEnv("JWT_EXPIRATION_MINUTES", "15"))
	if err != nil {
		expMinutes = 15
	}

	return &Config{
		AppName:    getEnv("APP_NAME", "Backend"),
		AppEnv:     appEnv,
		ServerPort: getEnv("APP_PORT", "8080"),
		GinMode:    ginMode,

		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "1521"),
		DBService:  getEnv("DB_SERVICE", ""),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),

		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTExpirationMinutes: expMinutes,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
