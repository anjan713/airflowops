package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	LogLevel    string
	DatabaseURL string
	UploadDir   string
	HelmFake    bool
	KubeFake    bool
	AirflowFake bool
	MCPEnabled  bool
}

func Load() Config {
	return Config{
		Port:        env("PORT", "8080"),
		LogLevel:    env("LOG_LEVEL", "info"),
		DatabaseURL: env("DATABASE_URL", "postgres://airflowops:airflowops@localhost:5432/airflowops?sslmode=disable"),
		UploadDir:   env("UPLOAD_DIR", "./uploads"),
		HelmFake:    envBool("HELM_FAKE", true),
		KubeFake:    envBool("KUBE_FAKE", true),
		AirflowFake: envBool("AIRFLOW_FAKE", true),
		MCPEnabled:  envBool("MCP_ENABLED", true),
	}
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
