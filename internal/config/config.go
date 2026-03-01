package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	OpenAI   OpenAIConfig
	App      AppConfig
}

type ServerConfig struct {
	Port    string `mapstructure:"SERVER_PORT"`
	GinMode string `mapstructure:"GIN_MODE"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"DB_HOST"`
	Port     string `mapstructure:"DB_PORT"`
	User     string `mapstructure:"DB_USER"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME"`
	SSLMode  string `mapstructure:"DB_SSLMODE"`
	MaxConns int32  `mapstructure:"DB_MAX_CONNS"`
	MinConns int32  `mapstructure:"DB_MIN_CONNS"`
}

func (d DatabaseConfig) DSN() string {
	return "postgres://" + d.User + ":" + d.Password + "@" + d.Host + ":" + d.Port + "/" + d.Name + "?sslmode=" + d.SSLMode
}

type JWTConfig struct {
	Secret             string `mapstructure:"JWT_SECRET"`
	ExpiryHours        int    `mapstructure:"JWT_EXPIRY_HOURS"`
	RefreshExpiryHours int    `mapstructure:"JWT_REFRESH_EXPIRY_HOURS"`
}

type OpenAIConfig struct {
	APIKey string `mapstructure:"OPENAI_API_KEY"`
}

type AppConfig struct {
	LogLevel           string   `mapstructure:"LOG_LEVEL"`
	CORSAllowedOrigins []string `mapstructure:"-"`
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Ignore error if .env doesn't exist — env vars still work
	_ = viper.ReadInConfig()

	cfg := &Config{
		Server: ServerConfig{
			Port:    getStringOrDefault("SERVER_PORT", "8080"),
			GinMode: getStringOrDefault("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getStringOrDefault("DB_HOST", "localhost"),
			Port:     getStringOrDefault("DB_PORT", "5432"),
			User:     getStringOrDefault("DB_USER", "bloguser"),
			Password: getStringOrDefault("DB_PASSWORD", "blogpass"),
			Name:     getStringOrDefault("DB_NAME", "goblog"),
			SSLMode:  getStringOrDefault("DB_SSLMODE", "disable"),
			MaxConns: int32(viper.GetInt("DB_MAX_CONNS")),
			MinConns: int32(viper.GetInt("DB_MIN_CONNS")),
		},
		JWT: JWTConfig{
			Secret:             getStringOrDefault("JWT_SECRET", "default-secret-change-me"),
			ExpiryHours:        getIntOrDefault("JWT_EXPIRY_HOURS", 24),
			RefreshExpiryHours: getIntOrDefault("JWT_REFRESH_EXPIRY_HOURS", 168),
		},
		OpenAI: OpenAIConfig{
			APIKey: viper.GetString("OPENAI_API_KEY"),
		},
		App: AppConfig{
			LogLevel: getStringOrDefault("LOG_LEVEL", "debug"),
		},
	}

	if cfg.Database.MaxConns == 0 {
		cfg.Database.MaxConns = 25
	}
	if cfg.Database.MinConns == 0 {
		cfg.Database.MinConns = 5
	}

	origins := getStringOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	cfg.App.CORSAllowedOrigins = strings.Split(origins, ",")

	return cfg, nil
}

func getStringOrDefault(key, defaultVal string) string {
	v := viper.GetString(key)
	if v == "" {
		return defaultVal
	}
	return v
}

func getIntOrDefault(key string, defaultVal int) int {
	v := viper.GetInt(key)
	if v == 0 {
		return defaultVal
	}
	return v
}
