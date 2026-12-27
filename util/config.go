package util

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ENVIRONMENT string `mapstructure:"ENVIRONMENT"`
	DBSource      string `mapstructure:"DB_SOURCE"`
	HTTPServerAddress string `mapstructure:"HTTP_SERVER_ADDRESS"`
	TokenSymmetricKey string `mapstructure:"TOKEN_SYMMETRIC_KEY"`
	AccessTokenDuration time.Duration `mapstructure:"ACCESS_TOKEN_DURATION"`
	RefreshTokenDuration time.Duration`mapstructure:"REFRESH_TOKEN_DURATION"`
	GRPCServerAddress string `mapstructure:"GRPC_SERVER_ADDRESS"`
	RedisAddress string `mapstructure:"REDIS_ADDRESS"`
	EmailSenderName      string        `mapstructure:"EMAIL_SENDER_NAME"`
	EmailSenderAddress   string        `mapstructure:"EMAIL_SENDER_ADDRESS"`
	EmailSenderPassword  string        `mapstructure:"EMAIL_SENDER_PASSWORD"`
	AllowedOrigins       []string      `mapstructure:"ALLOWED_ORIGINS"`
	FrontendURL string `mapstructure:"FRONTEND_URL"`
	RedisTLS    bool   `mapstructure:"REDIS_TLS"`
}

// LoadConfig loads configuration from environment variables or a from config file.
func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")
	// to read environment variables from the system, we need to call AutomaticEnv() function
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}