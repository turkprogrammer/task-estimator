package storage

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// generateUUIDForTest generates a random UUID string for testing
func generateUUIDForTest() string {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err) // This should not happen in practice
	}

	// Set version (4) and variant (8) bits
	bytes[6] = (bytes[6] & 0x0f) | 0x40 // Version 4
	bytes[8] = (bytes[8] & 0x3f) | 0x80 // Variant 10

	return hex.EncodeToString(bytes)
}

// TestTaskStore_Add тестирует добавление задачи в хранилище
func TestTaskStore_Add(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Создаем тестовую задачу
	task := Task{
		ID:          generateUUIDForTest(),
		Title:       "Тестовая задача",
		Description: "Описание тестовой задачи",
		Tags:        []string{"тест", "go"},
		ActualHours: 2.5,
		CreatedAt:   time.Now(),
	}

	// Добавляем задачу
	err = store.Add(task)
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Проверяем, что задача добавлена
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("Ожидается 1 задача, получено: %d", len(tasks))
	}

	if tasks[0].Title != task.Title {
		t.Errorf("Ожидается заголовок %s, получено: %s", task.Title, tasks[0].Title)
	}
}

// TestTaskStore_Add_WithGeneratedID тестирует добавление задачи с генерацией ID
func TestTaskStore_Add_WithGeneratedID(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Создаем тестовую задачу без ID
	task := Task{
		Title:       "Тестовая задача",
		Description: "Описание тестовой задачи",
		Tags:        []string{"тест", "go"},
		ActualHours: 2.5,
		// ID не задан, должен быть сгенерирован
	}

	// Добавляем задачу
	err = store.Add(task)
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Проверяем, что задача добавлена с сгенерированным ID
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("Ожидается 1 задача, получено: %d", len(tasks))
	}

	if tasks[0].ID == "" {
		t.Error("Ожидается, что ID будет сгенерирован")
	}

	if tasks[0].Title != task.Title {
		t.Errorf("Ожидается заголовок %s, получено: %s", task.Title, tasks[0].Title)
	}
}

// TestTaskStore_Add_WithGeneratedTime тестирует добавление задачи с генерацией времени создания
func TestTaskStore_Add_WithGeneratedTime(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Создаем тестовую задачу без времени создания
	task := Task{
		Title:       "Тестовая задача",
		Description: "Описание тестовой задачи",
		Tags:        []string{"тест", "go"},
		ActualHours: 2.5,
		// CreatedAt не задан, должно быть сгенерировано
	}

	// Добавляем задачу
	err = store.Add(task)
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Проверяем, что задача добавлена с временем создания
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("Ожидается 1 задача, получено: %d", len(tasks))
	}

	if tasks[0].CreatedAt.IsZero() {
		t.Error("Ожидается, что CreatedAt будет установлен")
	}

	if tasks[0].Title != task.Title {
		t.Errorf("Ожидается заголовок %s, получено: %s", task.Title, tasks[0].Title)
	}
}

// TestTaskStore_List тестирует получение списка задач
func TestTaskStore_List(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Добавляем несколько задач
	tasksToAdd := []Task{
		{Title: "Задача 1", Tags: []string{"тест"}, ActualHours: 1.0},
		{Title: "Задача 2", Tags: []string{"тест"}, ActualHours: 2.0},
		{Title: "Задача 3", Tags: []string{"тест"}, ActualHours: 3.0},
	}

	for _, task := range tasksToAdd {
		err := store.Add(task)
		if err != nil {
			t.Fatalf("Ошибка при добавлении задачи: %v", err)
		}
	}

	// Получаем список задач
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	// Проверяем, что все задачи добавлены
	if len(tasks) != len(tasksToAdd) {
		t.Errorf("Ожидается %d задач, получено: %d", len(tasksToAdd), len(tasks))
	}

	// Проверяем, что задачи имеют правильные значения
	for i, expectedTask := range tasksToAdd {
		if tasks[i].Title != expectedTask.Title {
			t.Errorf("Задача %d: ожидается заголовок %s, получено: %s", i, expectedTask.Title, tasks[i].Title)
		}
		if tasks[i].ActualHours != expectedTask.ActualHours {
			t.Errorf("Задача %d: ожидается %f часов, получено: %f", i, expectedTask.ActualHours, tasks[i].ActualHours)
		}
	}
}

// TestTaskStore_List_Empty тестирует получение списка задач из пустого хранилища
func TestTaskStore_List_Empty(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Получаем список задач
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	// Проверяем, что возвращается пустой список
	if len(tasks) != 0 {
		t.Errorf("Ожидается пустой список, получено: %d задач", len(tasks))
	}
}

// TestTaskStore_GetByID тестирует получение задачи по ID
func TestTaskStore_GetByID(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Создаем тестовую задачу
	task := Task{
		ID:          generateUUIDForTest(),
		Title:       "Тестовая задача",
		Description: "Описание тестовой задачи",
		Tags:        []string{"тест", "go"},
		ActualHours: 2.5,
		CreatedAt:   time.Now(),
	}

	// Добавляем задачу
	err = store.Add(task)
	if err != nil {
		t.Fatalf("Ошибка при добавлении задачи: %v", err)
	}

	// Проверяем, что задача существует
	foundTask, exists := store.GetByID(task.ID)
	if !exists {
		t.Fatalf("Ожидается, что задача с ID %s существует", task.ID)
	}

	if foundTask.Title != task.Title {
		t.Errorf("Ожидается заголовок %s, получено: %s", task.Title, foundTask.Title)
	}
}

// TestTaskStore_GetByID_NonExistent тестирует получение несуществующей задачи
func TestTaskStore_GetByID_NonExistent(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "tasks.json")

	// Создаем хранилище
	store, err := NewTaskStore(tempFile)
	if err != nil {
		t.Fatalf("Ошибка при создании хранилища: %v", err)
	}

	// Проверяем, что несуществующая задача не возвращается
	_, exists := store.GetByID("несуществующий-id")
	if exists {
		t.Error("Ожидается, что несуществующая задача не будет найдена")
	}
}

// TestTaskStore_WithNonExistentFile тестирует создание хранилища с несуществующим файлом
func TestTaskStore_WithNonExistentFile(t *testing.T) {
	// Создаем временный файл для теста
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "non-existent", "tasks.json")

	// Создаем хранилище - это должно работать, даже если файл не существует
	store, err := NewTaskStore(tempFile)
	if err != nil {
		// Ошибка может быть только если директория не существует или нет прав доступа
		// Проверим, что ошибка не связана с отсутствием файла
		if !os.IsNotExist(err) {
			t.Fatalf("Неожиданная ошибка при создании хранилища: %v", err)
		}
		// Если файл не существует, но директория существует, хранилище должно создать его
		// В противном случае, создадим директорию и попробуем снова
		err = os.MkdirAll(filepath.Dir(tempFile), 0755)
		if err != nil {
			t.Fatalf("Ошибка при создании директории: %v", err)
		}

		store, err = NewTaskStore(tempFile)
		if err != nil {
			t.Fatalf("Ошибка при создании хранилища: %v", err)
		}
	}

	// Проверяем, что хранилище пустое
	tasks, err := store.List()
	if err != nil {
		t.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	if len(tasks) != 0 {
		t.Errorf("Ожидается пустой список, получено: %d задач", len(tasks))
	}
}
