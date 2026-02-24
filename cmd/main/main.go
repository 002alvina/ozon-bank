package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"

	_ "alvina-test-ozon/docs"
	"alvina-test-ozon/internal/service/shortener"
	"alvina-test-ozon/internal/storage"
	"alvina-test-ozon/internal/storage/memory"
	appconfig "alvina-test-ozon/pkg/config"
	"alvina-test-ozon/pkg/httpapi"
	"alvina-test-ozon/pkg/postgres"
)

// @title Сокращатель ссылок - тестовое в OZON
// @version 1.0
// @BasePath /
// @schemes http
func main() {
	configPath := flag.String("config", "config/config.yaml", "Путь до конфига")
	flag.Parse()

	cfg, err := appconfig.Load(*configPath)
	if err != nil {
		log.Fatalf("Ошибка в загрузке конфига: %v", err)
	}

	repository, err := buildRepository(cfg)
	if err != nil {
		log.Fatalf("Не получилось создать репозитории: %v", err)
	}
	defer repository.Close()

	generator, err := shortener.NewHashGenerator(cfg.Hash.Length, cfg.Hash.Alphabet)
	if err != nil {
		log.Fatalf("Ошибка в инициализации генератора хеша: %v", err)
	}

	service := shortener.NewService(repository, generator)
	handler := httpapi.NewHandler(service, cfg.Server.BaseURL)

	addr := cfg.Server.Address()
	log.Printf("Сокращатель ссылок запущен на %s (хранилище=%s)", addr, cfg.Storage.Type)
	log.Fatal(http.ListenAndServe(addr, httpapi.NewRouter(handler)))
}

func buildRepository(cfg appconfig.Config) (storage.Repository, error) {
	switch cfg.Storage.Type {
	case "memory":
		return memory.New(), nil
	case "postgres":
		return postgres.New(context.Background(), cfg.Storage.Postgres.DSN)
	default:
		return nil, fmt.Errorf("Неподдреживаемый тип хранилища: %s", cfg.Storage.Type)
	}
}
