package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config — наша конфигурация приложения.
type Config struct {
	AppName            string `json:"app_name"`
	Port               int    `json:"port"`
	Debug              bool   `json:"debug"`
	LogLevel           string `json:"log_level"` // debug|info|warn|error
	ReadTimeoutSeconds int    `json:"read_timeout_seconds"`

	DB struct {
		DSN          string `json:"dsn"`
		MaxOpenConns int    `json:"max_open_conns"`
	} `json:"db"`
}

// defaultConfig — значения "из коробки".
func defaultConfig() Config {
	var cfg Config
	cfg.AppName = "MyApp"
	cfg.Port = 8080
	cfg.Debug = false
	cfg.LogLevel = "info"
	cfg.ReadTimeoutSeconds = 5
	cfg.DB.DSN = "postgres://user:pass@localhost:5432/myapp?sslmode=disable"
	cfg.DB.MaxOpenConns = 10
	return cfg
}

// LoadConfig загружает конфигурацию: defaults -> файл (если есть) -> env-переменные. Делает простую валидацию.
func LoadConfig(filePath string) (Config, error) {
	cfg := defaultConfig()

	// 1) Файл конфигурации (опционально)
	if filePath != "" {
		if b, err := os.ReadFile(filePath); err == nil {
			if err := json.Unmarshal(b, &cfg); err != nil {
				return cfg, fmt.Errorf("не удалось распарсить %s: %w", filePath, err)
			}
		} else if !os.IsNotExist(err) {
			// Если файл существует, но недоступен — это ошибка.
			return cfg, fmt.Errorf("ошибка чтения %s: %w", filePath, err)
		}
	}

	// 2) Переопределение из переменных окружения
	envOverrideString(&cfg.AppName, "APP_NAME")
	envOverrideInt(&cfg.Port, "PORT")
	envOverrideBool(&cfg.Debug, "DEBUG")
	envOverrideString(&cfg.LogLevel, "LOG_LEVEL")
	envOverrideInt(&cfg.ReadTimeoutSeconds, "READ_TIMEOUT_SECONDS")

	envOverrideString(&cfg.DB.DSN, "DB_DSN")
	envOverrideInt(&cfg.DB.MaxOpenConns, "DB_MAX_OPEN_CONNS")

	// 3) Валидация
	if cfg.Port < 1 || cfg.Port > 65535 {
		return cfg, fmt.Errorf("некорректный PORT: %d (ожидается 1..65535)", cfg.Port)
	}
	switch strings.ToLower(cfg.LogLevel) {
	case "debug", "info", "warn", "error":
		// ok
	default:
		return cfg, fmt.Errorf("некорректный LOG_LEVEL: %q (ожидается debug|info|warn|error)", cfg.LogLevel)
	}
	if cfg.DB.MaxOpenConns < 1 {
		return cfg, fmt.Errorf("DB_MAX_OPEN_CONNS должен быть >= 1 (сейчас %d)", cfg.DB.MaxOpenConns)
	}
	if cfg.ReadTimeoutSeconds < 0 {
		return cfg, fmt.Errorf("READ_TIMEOUT_SECONDS не может быть отрицательным (сейчас %d)", cfg.ReadTimeoutSeconds)
	}

	return cfg, nil
}

// Вспомогательные функции для чтения env с парсингом типов.
func envOverrideString(dst *string, key string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		*dst = v
	}
}

func envOverrideInt(dst *int, key string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}

func envOverrideBool(dst *bool, key string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			*dst = b
		}
	}
}

func main() {
	cfg, err := LoadConfig("config.json") // можно передать "" если файла нет/не нужен
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка конфигурации:", err)
		os.Exit(1)
	}

	fmt.Println("— Конфигурация загружена —")
	fmt.Printf("AppName=%s, Port=%d, Debug=%v, LogLevel=%s, ReadTimeout=%ds\n",
		cfg.AppName, cfg.Port, cfg.Debug, cfg.LogLevel, cfg.ReadTimeoutSeconds)
	fmt.Printf("DB: DSN=%s, MaxOpenConns=%d\n", cfg.DB.DSN, cfg.DB.MaxOpenConns)

	// Здесь могла бы быть инициализация логгера/БД/HTTP‑сервера, использующая cfg.
	fmt.Printf("Старт %s на :%d ...\n", cfg.AppName, cfg.Port)
}
