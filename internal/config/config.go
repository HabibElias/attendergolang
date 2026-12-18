package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Database struct {
	Path string
}

type App struct {
	Host        string
	Port        int
	Listen      string
	Shutdown    int
	Service     string
	URL         string
	FrontendURL string
}

type Security struct {
	Complexity      int
	Secret          string
	AccessExpiries  int
	RefreshExpiries int
}

type Config struct {
	DB        Database
	App       App
	Security  Security
	Hardening Hardening
}

var CFG *Config

func InitConfig() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("INFO: .env file not found, using environment variables and safe dev defaults")
	}

	secret := getEnvString(
		"SECURITY_SECRET",
		devSecretDefault,
	)
	if len(secret) < 32 {
		log.Fatalf("FATAL: SECURITY_SECRET must be at least 32 characters (current: %d)", len(secret))
	}

	app := App{
		Host:        getEnvString("APP_HOST", "0.0.0.0"),
		Port:        getEnvInt("APP_PORT", 8080),
		Shutdown:    getEnvInt("APP_SHUTDOWN", 15),
		Service:     getEnvString("APP_SERVICE", "attender-api"),
		URL:         getEnvString("APP_URL", "http://localhost:8080"),
		FrontendURL: getEnvString("FRONTEND_URL", "http://localhost:3000"),
	}
	app.Listen = fmt.Sprintf("%s:%d", app.Host, app.Port)

	CFG = &Config{
		DB: Database{
			Path: getEnvString("DB_PATH", "./data/attender.db"),
		},
		App: app,
		Security: Security{
			Complexity:      getEnvInt("SECURITY_COMPLEXITY", 10),
			Secret:          secret,
			AccessExpiries:  getEnvInt("SECURITY_ACCESS_EXPIRIES", 900),
			RefreshExpiries: getEnvInt("SECURITY_REFRESH_EXPIRIES", 604800),
		},
		Hardening: loadHardening(secret),
	}
}

func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		log.Printf("WARNING: invalid integer for %s=%q, using default %d", key, raw, defaultValue)
		return defaultValue
	}
	return parsed
}
