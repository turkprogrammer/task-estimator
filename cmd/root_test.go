package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"task-estimator/internal/config"
)

// TestAddCommand тестирует команду add
func TestAddCommand(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Тестируем команду add
	cmd := addCmd
	cmd.SetArgs([]string{
		"--title", "Test task",
		"--tags", "test,go",
		"--actual-hours", "2.5",
	})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)
	cmd.SetErr(output) // Также перехватываем stderr

	// Выполняем команду
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при выполнении команды add: %v", err)
	}

	// Проверяем вывод
	expectedOutput := "Added task: Test task"
	actualOutput := output.String()
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Ожидается вывод '%s', получено: '%s'", expectedOutput, actualOutput)
	}

	// Проверяем, что задача была добавлена в файл
	if _, err := os.Stat(cfg.TasksFile); os.IsNotExist(err) {
		t.Error("Файл задач не был создан")
	}
}

// TestListCommand тестирует команду list
func TestListCommand(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Сначала добавим задачу
	addCmd.SetArgs([]string{
		"--title", "Test task for list",
		"--tags", "test,go",
		"--actual-hours", "2.5",
	})

	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Теперь тестируем команду list
	cmd := listCmd
	cmd.SetArgs([]string{})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при выполнении команды list: %v", err)
	}

	// Проверяем вывод
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Test task for list") {
		t.Errorf("Ожидается, что вывод будет содержать 'Test task for list', получено: '%s'", actualOutput)
	}

	if !strings.Contains(actualOutput, "Found 1 tasks:") {
		t.Errorf("Ожидается, что вывод будет содержать 'Found 1 tasks:', получено: '%s'", actualOutput)
	}
}

// TestTrainCommand тестирует команду train
func TestTrainCommand(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Сначала добавим задачи
	addCmd.SetArgs([]string{
		"--title", "Task 1",
		"--tags", "test,go",
		"--actual-hours", "2.5",
	})

	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	addCmd.SetArgs([]string{
		"--title", "Task 2",
		"--tags", "backend,go",
		"--actual-hours", "3.0",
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

	// Проверяем вывод
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Training model with 2 tasks...") {
		t.Errorf("Ожидается, что вывод будет содержать 'Training model with 2 tasks...', получено: '%s'", actualOutput)
	}

	if !strings.Contains(actualOutput, "Model training completed and saved.") {
		t.Errorf("Ожидается, что вывод будет содержать 'Model training completed and saved.', получено: '%s'", actualOutput)
	}

	// Проверяем, что файл модели был создан
	if _, err := os.Stat(cfg.ModelFile); os.IsNotExist(err) {
		t.Error("Файл модели не был создан")
	}
}

// TestEstimateCommand тестирует команду estimate
func TestEstimateCommand(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Сначала добавим задачи
	addCmd.SetArgs([]string{
		"--title", "Task 1",
		"--tags", "test,go",
		"--actual-hours", "2.5",
	})

	err = addCmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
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
		"--title", "New task",
		"--tags", "test,go",
	})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("Ошибка при выполнении команды estimate: %v", err)
	}

	// Проверяем вывод
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Estimated time:") {
		t.Errorf("Ожидается, что вывод будет содержать 'Estimated time:', получено: '%s'", actualOutput)
	}
}

// TestEstimateCommand_WithoutModel тестирует команду estimate без обученной модели
func TestEstimateCommand_WithoutModel(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Пытаемся выполнить estimate без обучения модели
	cmd := estimateCmd
	cmd.SetArgs([]string{
		"--title", "New task",
		"--tags", "test,go",
	})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду - это должно завершиться с ошибкой
	err = cmd.Execute()
	if err == nil {
		t.Error("Ожидается, что команда estimate без модели завершится с ошибкой")
	}

	// Проверяем, что ошибка связана с отсутствием модели
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "Model file does not exist. Run 'train' command first.") {
		t.Errorf("Ожидается сообщение об ошибке отсутствия модели, получено: '%s'", actualOutput)
	}
}

// TestTrainCommand_WithoutTasks тестирует команду train без задач
func TestTrainCommand_WithoutTasks(t *testing.T) {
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

	// Инициализируем конфигурацию
	initConfig()

	// Пытаемся выполнить train без задач
	cmd := trainCmd
	cmd.SetArgs([]string{})

	// Перехватываем stdout
	output := &bytes.Buffer{}
	cmd.SetOut(output)

	// Выполняем команду - это должно завершиться с ошибкой
	err = cmd.Execute()
	if err == nil {
		t.Error("Ожидается, что команда train без задач завершится с ошибкой")
	}

	// Проверяем, что ошибка связана с отсутствием задач
	actualOutput := output.String()
	if !strings.Contains(actualOutput, "No tasks available for training. Add some tasks first.") {
		t.Errorf("Ожидается сообщение об ошибке отсутствия задач, получено: '%s'", actualOutput)
	}
}
