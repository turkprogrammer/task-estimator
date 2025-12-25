package model

import (
	"os"
	"path/filepath"
	"testing"

	"task-estimator/internal/storage"
)

// TestModel_Train_WithValidation тестирует обучение модели с валидацией
func TestModel_Train_WithValidation(t *testing.T) {
	model := NewModel()

	// Подготовим достаточно задач для валидации
	tasks := []storage.Task{
		{
			Title:       "Разработка API для аутентификации",
			Tags:        []string{"backend", "Go", "auth"},
			ActualHours: 4.0,
		},
		{
			Title:       "Исправление CSS бага",
			Tags:        []string{"frontend", "CSS", "bug"},
			ActualHours: 1.5,
		},
		{
			Title:       "Добавление базы данных",
			Tags:        []string{"backend", "database", "Go"},
			ActualHours: 3.0,
		},
		{
			Title:       "Оптимизация запросов",
			Tags:        []string{"backend", "database", "optimization"},
			ActualHours: 2.5,
		},
		{
			Title:       "Рефакторинг кода",
			Tags:        []string{"refactoring", "Go"},
			ActualHours: 2.0,
		},
	}

	// Обучаем модель
	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Проверяем, что деревья созданы
	if len(model.trees) == 0 {
		t.Error("Ожидается, что модель будет содержать деревья после обучения")
	}

	// Проверяем, что словари заполнены
	if len(model.vocab) == 0 {
		t.Error("Ожидается, что словарь будет заполнен после обучения")
	}

	if len(model.tagMap) == 0 {
		t.Error("Ожидается, что тег-маппинг будет заполнен после обучения")
	}
}

// TestModel_Train_SmallDataset тестирует параметры для малого датасета
func TestModel_Train_SmallDataset(t *testing.T) {
	model := NewModel()

	// Подготовим мало задач
	tasks := []storage.Task{
		{
			Title:       "Разработка API",
			Tags:        []string{"backend", "Go"},
			ActualHours: 4.0,
		},
		{
			Title:       "Исправление бага",
			Tags:        []string{"frontend", "bug"},
			ActualHours: 1.5,
		},
	}

	// Обучаем модель
	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Для малого датасета ожидаем определенное количество деревьев
	expectedNumTrees := model.getNumTrees(len(tasks))
	if len(model.trees) != expectedNumTrees {
		t.Errorf("Ожидается %d деревьев для %d задач, получено: %d",
			expectedNumTrees, len(tasks), len(model.trees))
	}
}

// TestModel_SaveLoad_WithTrees тестирует сохранение и загрузку с деревьями
func TestModel_SaveLoad_WithTrees(t *testing.T) {
	// Создаем модель и обучаем её
	model := NewModel()

	tasks := []storage.Task{
		{
			Title:       "Разработка API для аутентификации",
			Tags:        []string{"backend", "Go", "auth"},
			ActualHours: 4.0,
		},
		{
			Title:       "Исправление CSS бага",
			Tags:        []string{"frontend", "CSS", "bug"},
			ActualHours: 1.5,
		},
	}

	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Сохраняем модель во временный файл
	tempDir := t.TempDir()
	modelFile := filepath.Join(tempDir, "model.json")

	err = model.Save(modelFile)
	if err != nil {
		t.Fatalf("Ошибка при сохранении модели: %v", err)
	}

	// Проверяем, что файл существует
	if _, err := os.Stat(modelFile); os.IsNotExist(err) {
		t.Fatalf("Файл модели не был создан: %v", err)
	}

	// Создаем новую модель и загружаем её
	newModel := &Model{}
	err = newModel.Load(modelFile)
	if err != nil {
		t.Fatalf("Ошибка при загрузке модели: %v", err)
	}

	// Проверяем, что деревья загружены
	if len(newModel.trees) == 0 {
		t.Error("Ожидается, что деревья будут загружены")
	}

	// Проверяем, что словари загружены
	if len(newModel.vocab) == 0 {
		t.Error("Ожидается, что словарь будет загружен")
	}

	if len(newModel.tagMap) == 0 {
		t.Error("Ожидается, что тег-маппинг будет загружен")
	}

	// Проверяем, что векторайзер создан
	if newModel.vectorizer == nil {
		t.Error("Ожидается, что векторайзер будет создан при загрузке")
	}
}

// TestModel_GetNumTrees тестирует динамическое определение числа деревьев
func TestModel_GetNumTrees(t *testing.T) {
	model := NewModel()

	cases := []struct {
		numTasks int
		expected int
	}{
		{5, 50},    // Маленький датасет
		{15, 50},   // Маленький датасет
		{25, 75},   // Средний датасет
		{45, 75},   // Средний датасет
		{55, 100},  // Большой датасет
		{100, 100}, // Большой датасет
	}

	for _, c := range cases {
		result := model.getNumTrees(c.numTasks)
		if result != c.expected {
			t.Errorf("Для %d задач ожидается %d деревьев, получено: %d",
				c.numTasks, c.expected, result)
		}
	}
}

// TestModel_GetMaxDepth тестирует динамическое определение максимальной глубины
func TestModel_GetMaxDepth(t *testing.T) {
	model := NewModel()

	cases := []struct {
		numTasks int
		expected int
	}{
		{5, 5},    // Маленький датасет
		{15, 5},   // Маленький датасет
		{25, 7},   // Средний датасет
		{45, 7},   // Средний датасет
		{55, 10},  // Большой датасет
		{100, 10}, // Большой датасет
	}

	for _, c := range cases {
		result := model.getMaxDepth(c.numTasks)
		if result != c.expected {
			t.Errorf("Для %d задач ожидается максимальная глубина %d, получено: %d",
				c.numTasks, c.expected, result)
		}
	}
}

// TestModel_CalculateMetrics тестирует вычисление метрик
func TestModel_CalculateMetrics(t *testing.T) {
	model := NewModel()

	// Тестируем MAE
	actual := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	predicted := []float64{1.1, 2.1, 2.9, 4.1, 4.9}

	mae := model.calculateMAE(actual, predicted)

	// Проверяем, что MAE близка к ожидаемому значению (с учетом небольшой погрешности)
	if mae > 0.2 { // Должно быть близко к 0.1
		t.Errorf("Ожидается MAE ~0.1, получено: %f", mae)
	}

	// Тестируем MSE
	mse := model.calculateMSE(actual, predicted)

	if mse > 0.02 { // Должно быть близко к 0.01
		t.Errorf("Ожидается MSE ~0.01, получено: %f", mse)
	}
}
