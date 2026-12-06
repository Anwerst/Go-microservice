package utils

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPAddr string

	RateRPS   float64
	RateBurst int

	LogJSON bool

	// MinIO / S3
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool
}

func LoadConfig() Config {
	cfg := Config{
		HTTPAddr:  ":8080",
		RateRPS:   1000,
		RateBurst: 5000,
		LogJSON:   false,

		MinioEndpoint:  "",
		MinioAccessKey: "",
		MinioSecretKey: "",
		MinioBucket:    "",
		MinioUseSSL:    false,
	}

	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("RATE_RPS"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			cfg.RateRPS = f
		}
	}
	if v := os.Getenv("RATE_BURST"); v != "" {
		if i, err := strconv.Atoi(v); err == nil && i > 0 {
			cfg.RateBurst = i
		}
	}
	if v := os.Getenv("LOG_JSON"); v != "" {
		cfg.LogJSON = (v == "1" || v == "true" || v == "TRUE")
	}

	cfg.MinioEndpoint = os.Getenv("MINIO_ENDPOINT")
	cfg.MinioAccessKey = os.Getenv("MINIO_ACCESS_KEY")
	cfg.MinioSecretKey = os.Getenv("MINIO_SECRET_KEY")
	cfg.MinioBucket = os.Getenv("MINIO_BUCKET")
	if v := os.Getenv("MINIO_USE_SSL"); v != "" {
		cfg.MinioUseSSL = (v == "1" || v == "true" || v == "TRUE")
	}

	return cfg
}
