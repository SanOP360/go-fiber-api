package util

import (
    "os"
)

type Config struct {
    Port         string
    StorageDir   string
    ProcessorURL string
    DBHost       string
    DBPort       string
    DBUser       string
    DBPassword   string
    DBName       string
    DBSSLMode    string
}

func LoadConfig() Config {
    return Config{
        Port:         getEnv("PORT", "8080"),
        StorageDir:   getEnv("STORAGE_DIR", "data"),
        ProcessorURL: getEnv("PROCESSOR_URL", "http://localhost:8000"),
        DBHost:       getEnv("DB_HOST", "localhost"),
        DBPort:       getEnv("DB_PORT", "5432"),
        DBUser:       getEnv("DB_USER", "postgres"),
        DBPassword:   getEnv("DB_PASSWORD", "Sanjay@123"),
        DBName:       getEnv("DB_NAME", "media_editor"),
        DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
    }
}

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}


