package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Protocol string        `yaml:"protocol"`
		Host     string        `yaml:"host"`
		Port     string        `yaml:"port"`
		Timeout  time.Duration `yaml:"timeout"`
	} `yaml:"server"`
	RedisClient struct {
		Addr     string        `yaml:"addr"`
		Password string        `yaml:"password"`
		DB       int           `yaml:"db"`
		Timeout  time.Duration `yaml:"timeout"`
	} `yaml:"redis_client"`
	PostgresClient struct {
		Host     string        `yaml:"host"`
		User     string        `yaml:"user"`
		Password string        `yaml:"password"`
		DBName   string        `yaml:"dbname"`
		Port     string        `yaml:"port"`
		Timeout  time.Duration `yaml:"timeout"`
		SslMode  string        `yaml:"ssl_mode"`
	} `yaml:"postgres_client"`
	JWTManager struct {
		PrivatePemPath string        `yaml:"private_pem_path"`
		PublicPemPath  string        `yaml:"public_pem_path"`
		AccessTTL      time.Duration `yaml:"access_ttl"`
		RefreshTTL     time.Duration `yaml:"refresh_ttl"`
	} `yaml:"jwt_manager"`
}

func (c *Config) MakeDSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port%s sslmode=%s",
		c.PostgresClient.Host,
		c.PostgresClient.User,
		c.PostgresClient.Password,
		c.PostgresClient.DBName,
		c.PostgresClient.Port,
		c.PostgresClient.SslMode,
	)
}

func LoadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	config := &Config{}
	if err := yaml.NewDecoder(f).Decode(config); err != nil {
		return nil, err
	}
	return config, nil
}
