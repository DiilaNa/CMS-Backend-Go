package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Load Environment variables


type Config struct{
	Port string
	DBHost string
	DBPort string
	DBUser string
	DBPassword string
	DBName string
	JWTAccessSecret string
	JWTRefreshSecret string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil{
		log.Println("No .env file found, reading from system environment variables")
	}

	return &Config{
		Port:             getEnv("PORT","8080"),
		DBHost:           getEnv("DB_HOST",""),
		DBPort: 		  getEnv("DB_PORT","4000"),
		DBUser:           getEnv("DB_USER", ""),
		DBPassword:       getEnv("DB_PASSWORD", ""),
		DBName:           getEnv("DB_NAME", "cms_db"),
		JWTAccessSecret:  getEnv("JWT_ACCESS_SECRET_KEY", ""),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET_KEY", ""),
	}
}

	func getEnv(key, fallback string) string  {
		if value, exists:= os.LookupEnv(key); exists && value != "" {
			return  value
		}
			return fallback
	}