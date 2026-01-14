package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	BotToken string `json:"bot_token"`
}

func GetBotToken() string {
	var configPath string
	var data []byte
	var err error

	// Список путей для поиска config.json
	searchPaths := []string{}

	// 1. Рядом с бинарником (для билда)
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		searchPaths = append(searchPaths, filepath.Join(exeDir, "config.json"))
	}

	// 2. В директории проекта - для dev запуска
	// Ищем от текущего файла вверх до корня проекта
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		projectDir := filepath.Dir(filepath.Dir(filepath.Dir(filename))) // pkg/systems/env.go -> pkg -> systems -> project root
		searchPaths = append(searchPaths, filepath.Join(projectDir, "config.json"))
	}

	// 3. В текущей рабочей директории
	if wd, err := os.Getwd(); err == nil {
		searchPaths = append(searchPaths, filepath.Join(wd, "config.json"))
	}

	// Ищем файл по порядку
	for _, path := range searchPaths {
		data, err = os.ReadFile(path)
		if err == nil {
			configPath = path
			break
		}
	}

	if configPath == "" {
		log.Fatalf("config.json не найден. Искал в: %v", searchPaths)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Ошибка парсинга config.json: %v", err)
	}

	if config.BotToken == "" {
		log.Fatal("bot_token не установлен в config.json")
	}

	return config.BotToken
}