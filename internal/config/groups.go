package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

type Group struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type GroupsConfig struct {
	Groups []Group `json:"groups"`
}

func GetGroups() []Group {
	var configPath string
	var data []byte
	var err error

	// Список путей для поиска groups.json
	searchPaths := []string{}

	// 1. Рядом с бинарником (для билда)
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		searchPaths = append(searchPaths, filepath.Join(exeDir, "groups.json"))
	}

	// 2. В директории проекта - для dev запуска
	// Ищем от текущего файла вверх до корня проекта
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		projectDir := filepath.Dir(filepath.Dir(filepath.Dir(filename))) // internal/config/groups.go -> internal -> config -> project root
		searchPaths = append(searchPaths, filepath.Join(projectDir, "groups.json"))
	}

	// 3. В текущей рабочей директории
	if wd, err := os.Getwd(); err == nil {
		searchPaths = append(searchPaths, filepath.Join(wd, "groups.json"))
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
		log.Fatalf("groups.json не найден. Искал в: %v", searchPaths)
	}

	var config GroupsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Ошибка парсинга groups.json: %v", err)
	}

	return config.Groups
}

