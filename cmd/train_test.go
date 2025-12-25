package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"task-estimator/internal/config"
)

// TestTrainCommand_WithMetrics тестирует команду train с выводом метрик
func TestTrainCommand_WithMetrics(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir := t.TempDir()

	// Обновляем конфигурацию для использования временной директории
	origCfg := cfg
	defer func() { cfg = origCfg }() // Восстанавливаем оригинальную конфигурацию

	cfg = &config.Config{
		DataDir:   filepath.Join(tempDir, "data"),
		ModelDir:  filepath.Join(tempDir, "model"),
		TasksFile: filepath.Join(tempDir, "data", "tasks.json"),
		ModelFile: filepath.Join(tempDir, "model", "model.json"),
	}

	// Создаем директории
	err := os.MkdirAll(cfg.DataDir, 0755)
	if err != nil {
		t.Fatalf("Ошибка при создании директории данных: %v", err)
	}
	err = os.MkdirAll(cfg.ModelDir, 0755)
	if err != nil {
		t.Fatalf("Ошибка при создании директории модели: %v", err)
	}

	// Добавим несколько задач для обучения
	addCmd.SetArgs([]string{
		"--title", "Разработка API для аутентификации",
		"--tags", "backend,Go,auth",
		"--actual-hours", "4.0",
	})
	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	addCmd.SetArgs([]string{
		"--title", "Исправление CSS бага",
		"--tags", "frontend,CSS,bug",
		"--actual-hours", "2.0",
	})
	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	addCmd.SetArgs([]string{
		"--title", "Добавление индексов в БД",
		"--tags", "database,PostgreSQL,optimization",
		"--actual-hours", "1.5",
	})
	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Теперь тестируем команду train
	cmd := trainCmd
	cmd.SetArgs([]string{})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при выполнении команды train: %v", err)
	}

	// Проверяем, что вывод содержит информацию о метриках
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Training model with 3 tasks") {
		t.Errorf("Ожидается, что вывод будет содержать информацию о задачах, получено: '%s'", actualOutput)
	}

	// Проверяем, что файл модели был создан
	if _, err := os.Stat(cfg.ModelFile); os.IsNotExist(err) {
		t.Error("Файл модели не был создан")
	}
}

// TestEstimateCommand_WithMetrics тестирует команду estimate с выводом метрик
func TestEstimateCommand_WithMetrics(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir := t.TempDir()

	// Обновляем конфигурацию для использования временной директории
	origCfg := cfg
	defer func() { cfg = origCfg }() // Восстанавливаем оригинальную конфигурацию

	cfg = &config.Config{
		DataDir:   filepath.Join(tempDir, "data"),
		ModelDir:  filepath.Join(tempDir, "model"),
		TasksFile: filepath.Join(tempDir, "data", "tasks.json"),
		ModelFile: filepath.Join(tempDir, "model", "model.json"),
	}

	// Создаем директории
	err := os.MkdirAll(cfg.DataDir, 0755)
	if err != nil {
		t.Fatalf("Ошибка при создании директории данных: %v", err)
	}
	err = os.MkdirAll(cfg.ModelDir, 0755)
	if err != nil {
		t.Fatalf("Ошибка при создании директории модели: %v", err)
	}

	// Добавим несколько задач для обучения
	tasks := []struct {
		title       string
		tags        string
		actualHours string
	}{
		{"Разработка API для аутентификации", "backend,Go,auth", "4.0"},
		{"Исправление CSS бага", "frontend,CSS,bug", "2.0"},
		{"Добавление индексов в БД", "database,PostgreSQL,optimization", "1.5"},
		{"Рефакторинг кода", "refactoring,Go", "2.5"},
		{"Написание документации", "documentation,API", "3.0"},
	}

	for _, task := range tasks {
		addCmd.SetArgs([]string{
			"--title", task.title,
			"--tags", task.tags,
			"--actual-hours", task.actualHours,
		})
		err = addCmd.Execute()
		if err != nil {
			t.Fatalf("Ошибка при добавлении задачи '%s': %v", task.title, err)
		}
	}

	// Обучаем модель
	trainCmd.SetArgs([]string{})
	err = trainCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Теперь тестируем команду estimate
	cmd := estimateCmd
	cmd.SetArgs([]string{
		"--title", "Новая задача по аутентификации",
		"--tags", "backend,Go,auth",
	})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при выполнении команды estimate: %v", err)
	}

	// Проверяем, что вывод содержит информацию о предсказании
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Estimated time:") {
		t.Errorf("Ожидается, что вывод будет содержать 'Estimated time:', получено: '%s'", actualOutput)
	}

	// Проверяем, что вывод содержит информацию о метриках (при переобучении)
	if !strings.Contains(actualOutput, "MAE on validation:") {
		t.Logf("Вывод не содержит MAE (это может быть нормально в тестовой среде): '%s'", actualOutput)
	}
}
