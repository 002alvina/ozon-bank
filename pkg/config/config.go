package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Server  ServerConfig  `koanf:"server"`
	Storage StorageConfig `koanf:"storage"`
	Hash    HashConfig    `koanf:"hash"`
}

type ServerConfig struct {
	Host                string `koanf:"host"`
	Port                int    `koanf:"port"`
	BaseURL             string `koanf:"base_url"`
	ReadTimeoutSeconds  int    `koanf:"read_timeout_seconds"`
	WriteTimeoutSeconds int    `koanf:"write_timeout_seconds"`
	IdleTimeoutSeconds  int    `koanf:"idle_timeout_seconds"`
}

type StorageConfig struct {
	Type     string         `koanf:"type"`
	Postgres PostgresConfig `koanf:"postgres"`
}

type PostgresConfig struct {
	DSN string `koanf:"dsn"`
}

type HashConfig struct {
	Length   int    `koanf:"length"`
	Alphabet string `koanf:"alphabet"`
}

func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c ServerConfig) ReadTimeout() time.Duration {
	return time.Duration(c.ReadTimeoutSeconds) * time.Second
}

func (c ServerConfig) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSeconds) * time.Second
}

func (c ServerConfig) IdleTimeout() time.Duration {
	return time.Duration(c.IdleTimeoutSeconds) * time.Second
}

func Load(path string) (Config, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return Config{}, fmt.Errorf("Ошибка в загрузке конфига: %w", err)
	}

	envKeyMapper := func(key string) string {
		trimmed := strings.TrimPrefix(key, "APP_")
		return strings.ToLower(strings.ReplaceAll(trimmed, "__", "."))
	}

	if err := k.Load(env.Provider("APP_", ".", envKeyMapper), nil); err != nil {
		return Config{}, fmt.Errorf("Ошибка в загрузке конфига: %w", err)
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, fmt.Errorf("Ошибка в загрузке конфига: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("Неправильный порт: должен быть в пределах 1..65535")
	}

	switch c.Storage.Type {
	case "memory", "postgres":
	default:
		return fmt.Errorf("Неподдерживаемый тип хранилища: %q", c.Storage.Type)
	}

	if c.Storage.Type == "postgres" && c.Storage.Postgres.DSN == "" {
		return fmt.Errorf("Отсуствует строка подключения к postgres")
	}

	if c.Hash.Length <= 0 {
		return fmt.Errorf("Длина хеша должна быть > 0")
	}

	if len(c.Hash.Alphabet) < 2 {
		return fmt.Errorf("Алфавит должен состоять как минимум из 2х символов")
	}

	return nil
}
