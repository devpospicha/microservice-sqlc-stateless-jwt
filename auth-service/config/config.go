package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort    string `mapstructure:"port"`
	AppEnv        string `mapstructure:"env"`
	DBDriver      string `mapstructure:"driver"`
	DBSource      string `mapstructure:"source"`
	RedisAddr     string `mapstructure:"addr"`
	RedisPass     string `mapstructure:"pass"`
	RedisDB       int    `mapstructure:"db"`
	JWTSecret     string `mapstructure:"secret"`
	JWTExpiryHour int    `mapstructure:"expiry_hour"`
}

func LoadConfig() *Config {
	// Set the file name and path
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath(".")        // Look in root
	viper.AddConfigPath("./config") // Look in /config folder

	// Enable environment variable overrides (e.g., DB_SOURCE)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("No config file found, using environment: %v", err)
	}

	var cfg Config

	// Unmarshal nested YAML keys into our flat struct
	// Note: We use sub-keys because of the nested YAML structure
	cfg.ServerPort = viper.GetString("server.port")
	cfg.AppEnv = viper.GetString("server.env")
	cfg.DBDriver = viper.GetString("db.driver")
	cfg.DBSource = viper.GetString("db.source")
	cfg.RedisAddr = viper.GetString("redis.addr")
	cfg.RedisPass = viper.GetString("redis.pass")
	cfg.RedisDB = viper.GetInt("redis.db")
	cfg.JWTSecret = viper.GetString("jwt.secret")
	cfg.JWTExpiryHour = viper.GetInt("jwt.expiry_hour")

	return &cfg
}
