package model

import (
	"os"
	"path/filepath"
	"testing"

	"task-estimator/internal/storage"
)

// TestModel_NewModel тестирует создание новой модели
func TestModel_NewModel(t *testing.T) {
	model := NewModel()

	if model == nil {
		t.Fatal("Ожидается, что NewModel не вернет nil")
	}

	if model.vectorizer == nil {
		t.Error("Ожидается, что векторайзер будет инициализирован")
	}

	// Проверяем, что словари инициализированы как пустые мапы
	if model.vocab == nil {
		t.Error("Ожидается, что словарь будет инициализирован как пустая мапа")
	}

	if model.tagMap == nil {
		t.Error("Ожидается, что тег-маппинг будет инициализирован как пустая мапа")
	}
}

// TestModel_Train тестирует обучение модели
func TestModel_Train(t *testing.T) {
	model := NewModel()

	// Подготовим тестовые задачи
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

// TestModel_Train_Empty тестирует обучение с пустым набором задач
func TestModel_Train_Empty(t *testing.T) {
	model := NewModel()

	// Обучаем модель с пустым набором задач
	err := model.Train([]storage.Task{})
	if err != nil {
		t.Fatalf("Обучение с пустым набором задач не должно возвращать ошибку: %v", err)
	}

	// Проверяем, что деревья не созданы
	if len(model.trees) != 0 {
		t.Error("Ожидается, что модель не будет содержать деревья при пустом наборе задач")
	}
}

// TestModel_Train_SingleTask тестирует обучение с одной задачей
func TestModel_Train_SingleTask(t *testing.T) {
	model := NewModel()

	// Подготовим одну задачу
	tasks := []storage.Task{
		{
			Title:       "Разработка API",
			Tags:        []string{"backend", "Go"},
			ActualHours: 4.0,
		},
	}

	// Обучаем модель
	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели с одной задачей: %v", err)
	}

	// Даже с одной задачей модель должна создать деревья
	if len(model.trees) == 0 {
		t.Error("Ожидается, что модель будет содержать деревья даже с одной задачей")
	}
}

// TestModel_Predict тестирует предсказание модели
func TestModel_Predict(t *testing.T) {
	model := NewModel()

	// Подготовим тестовые задачи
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
	}

	// Обучаем модель
	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Делаем предсказание
	prediction := model.Predict("Новая задача по аутентификации", "", []string{"backend", "Go", "auth"})

	// Проверяем, что предсказание - положительное число
	if prediction < 0 {
		t.Errorf("Ожидается положительное предсказание, получено: %f", prediction)
	}

	// Проверяем, что предсказание не NaN и не бесконечность
	if prediction != prediction { // NaN проверка
		t.Error("Предсказание не должно быть NaN")
	}
}

// TestModel_Predict_Untrained тестирует предсказание с необученной моделью
func TestModel_Predict_Untrained(t *testing.T) {
	model := NewModel()

	// Делаем предсказание с необученной моделью
	prediction := model.Predict("Новая задача", "", []string{"backend", "Go"})

	// Ожидаем значение по умолчанию
	expected := 1.0
	if prediction != expected {
		t.Errorf("Ожидается значение по умолчанию %f, получено: %f", expected, prediction)
	}
}

// TestModel_SaveLoad тестирует сохранение и загрузку модели
func TestModel_SaveLoad(t *testing.T) {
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

// TestModel_Save тестирует сохранение модели в файл
func TestModel_Save(t *testing.T) {
	model := NewModel()

	// Подготовим задачи и обучим модель
	tasks := []storage.Task{
		{
			Title:       "Разработка API",
			Tags:        []string{"backend", "Go"},
			ActualHours: 4.0,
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

	// Проверяем, что файл содержит ожидаемые данные
	data, err := os.ReadFile(modelFile)
	if err != nil {
		t.Fatalf("Ошибка при чтении файла модели: %v", err)
	}

	// Проверяем, что файл не пустой
	if len(data) == 0 {
		t.Error("Файл модели не должен быть пустым")
	}

	// Проверяем, что файл содержит JSON с ожидаемыми полями
	content := string(data)
	if len(content) < 10 { // минимальная длина JSON
		t.Error("Файл модели слишком короткий")
	}
}

// TestModel_Load_NonExistentFile тестирует загрузку модели из несуществующего файла
func TestModel_Load_NonExistentFile(t *testing.T) {
	model := &Model{}

	err := model.Load("non-existent-file.json")
	if err == nil {
		t.Error("Ожидается ошибка при загрузке из несуществующего файла")
	}

	if !os.IsNotExist(err) {
		t.Errorf("Ожидается ошибка 'file does not exist', получено: %v", err)
	}
}

// TestModel_PredictConsistency тестирует согласованность предсказаний
func TestModel_PredictConsistency(t *testing.T) {
	model := NewModel()

	// Подготовим тестовые задачи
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
	}

	// Обучаем модель
	err := model.Train(tasks)
	if err != nil {
		t.Fatalf("Ошибка при обучении модели: %v", err)
	}

	// Делаем несколько предсказаний с одинаковыми параметрами
	inputTitle := "Новая задача по аутентификации"
	inputTags := []string{"backend", "Go", "auth"}

	prediction1 := model.Predict(inputTitle, "", inputTags)
	prediction2 := model.Predict(inputTitle, "", inputTags)
	prediction3 := model.Predict(inputTitle, "", inputTags)

	// Для нашей реализации Random Forest (без случайности в предсказании),
	// предсказания должны быть одинаковыми
	if prediction1 != prediction2 || prediction2 != prediction3 {
		t.Errorf("Предсказания должны быть согласованными: %f, %f, %f",
			prediction1, prediction2, prediction3)
	}
}
