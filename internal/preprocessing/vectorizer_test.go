package preprocessing

import (
	"testing"

	"task-estimator/internal/storage"
)

// Task represents a task with its properties (for testing purposes)
type Task = storage.Task

// TestVectorizer_TextToVector тестирует преобразование текста в вектор
func TestVectorizer_TextToVector(t *testing.T) {
	vectorizer := NewVectorizer()

	// Обучаем векторайзер на тестовых данных
	tasks := []Task{
		{
			Title:       "Development of API for authentication",
			Description: "Create API endpoints for JWT authentication",
			Tags:        []string{"backend", "Go", "auth"},
			ActualHours: 4.0,
		},
		{
			Title:       "Fix CSS bug",
			Description: "Fix display on mobile devices",
			Tags:        []string{"frontend", "CSS", "bug"},
			ActualHours: 1.5,
		},
	}

	vectorizer.BuildVocabulary(tasks)

	// Тестируем преобразование текста в вектор
	text := "Development API"
	vector := vectorizer.TextToVector(text)

	// Проверяем, что вектор имеет правильную длину
	expectedLength := len(vectorizer.vocabulary)
	if len(vector) != expectedLength {
		t.Errorf("Ожидается длина вектора %d, получено: %d", expectedLength, len(vector))
	}

	// Проверяем, что вектор содержит значения для известных слов
	// Слова "development" и "api" должны быть в словаре (в нижнем регистре)
	devIndex, devExists := vectorizer.vocabulary["development"]
	apiIndex, apiExists := vectorizer.vocabulary["api"]

	if !devExists {
		t.Error("Ожидается, что слово 'development' будет в словаре")
	} else if vector[devIndex] == 0 {
		t.Error("Ожидается, что слово 'development' будет иметь ненулевое значение в векторе")
	}

	if !apiExists {
		t.Error("Ожидается, что слово 'api' будет в словаре")
	} else if vector[apiIndex] == 0 {
		t.Error("Ожидается, что слово 'api' будет иметь ненулевое значение в векторе")
	}
}

// TestVectorizer_TagsToVector тестирует преобразование тегов в вектор
func TestVectorizer_TagsToVector(t *testing.T) {
	vectorizer := NewVectorizer()

	// Обучаем векторайзер на тестовых данных
	tasks := []Task{
		{
			Title:       "Разработка API для аутентификации",
			Description: "Создать API endpoints для JWT аутентификации",
			Tags:        []string{"backend", "Go", "auth"},
			ActualHours: 4.0,
		},
		{
			Title:       "Исправление CSS бага",
			Description: "Поправить отображение на мобильных устройствах",
			Tags:        []string{"frontend", "CSS", "bug"},
			ActualHours: 1.5,
		},
	}

	vectorizer.BuildVocabulary(tasks)

	// Тестируем преобразование тегов в вектор
	tags := []string{"backend", "auth"}
	vector := vectorizer.TagsToVector(tags)

	// Проверяем, что вектор имеет правильную длину
	expectedLength := len(vectorizer.tagMap)
	if len(vector) != expectedLength {
		t.Errorf("Ожидается длина вектора %d, получено: %d", expectedLength, len(vector))
	}

	// Проверяем, что вектор содержит значения для известных тегов
	backendIndex, backendExists := vectorizer.tagMap["backend"]
	authIndex, authExists := vectorizer.tagMap["auth"]

	if !backendExists {
		t.Error("Ожидается, что тег 'backend' будет в маппинге")
	} else if vector[backendIndex] == 0 {
		t.Error("Ожидается, что тег 'backend' будет иметь ненулевое значение в векторе")
	}

	if !authExists {
		t.Error("Ожидается, что тег 'auth' будет в маппинге")
	} else if vector[authIndex] == 0 {
		t.Error("Ожидается, что тег 'auth' будет иметь ненулевое значение в векторе")
	}

	// Проверяем, что неизвестный тег не влияет на вектор
	unknownIndex, unknownExists := vectorizer.tagMap["unknown"]
	if unknownExists {
		if vector[unknownIndex] != 0 {
			t.Error("Ожидается, что неизвестный тег будет иметь нулевое значение в векторе")
		}
	}
}

// TestVectorizer_CombineVectors тестирует объединение текстового и тегового векторов
func TestVectorizer_CombineVectors(t *testing.T) {
	vectorizer := NewVectorizer()

	// Обучаем векторайзер на тестовых данных
	tasks := []Task{
		{
			Title:       "Разработка API",
			Description: "Создать API endpoints",
			Tags:        []string{"backend", "Go"},
			ActualHours: 4.0,
		},
	}

	vectorizer.BuildVocabulary(tasks)

	// Создаем тестовые векторы
	textVec := []float64{1.0, 0.0, 2.0} // Длина 3
	tagVec := []float64{1.0, 0.0}       // Длина 2

	// Объединяем векторы
	combinedVec := vectorizer.CombineVectors(textVec, tagVec)

	// Проверяем длину объединенного вектора
	expectedLength := len(textVec) + len(tagVec)
	if len(combinedVec) != expectedLength {
		t.Errorf("Ожидается длина объединенного вектора %d, получено: %d", expectedLength, len(combinedVec))
	}

	// Проверяем, что значения из текстового вектора находятся в начале
	for i, val := range textVec {
		if combinedVec[i] != val {
			t.Errorf("Значение в позиции %d не совпадает: ожидается %f, получено %f", i, val, combinedVec[i])
		}
	}

	// Проверяем, что значения из тегового вектора находятся в конце
	for i, val := range tagVec {
		pos := len(textVec) + i
		if combinedVec[pos] != val {
			t.Errorf("Значение в позиции %d не совпадает: ожидается %f, получено %f", pos, val, combinedVec[pos])
		}
	}
}

// TestVectorizer_BuildVocabulary тестирует построение словаря
func TestVectorizer_BuildVocabulary(t *testing.T) {
	vectorizer := NewVectorizer()

	// Подготовим тестовые задачи
	tasks := []Task{
		{
			Title:       "Development of API for authentication",
			Description: "Create API endpoints for JWT authentication",
			Tags:        []string{"backend", "Go", "auth"},
			ActualHours: 4.0,
		},
		{
			Title:       "Fix CSS bug",
			Description: "Fix display on mobile devices",
			Tags:        []string{"frontend", "CSS", "bug"},
			ActualHours: 1.5,
		},
	}

	vectorizer.BuildVocabulary(tasks)

	// Проверяем, что словари содержат ожидаемые элементы
	// Все слова будут в нижнем регистре после токенизации
	expectedWords := []string{"development", "api", "for", "authentication", "create", "endpoints", "jwt"}
	for _, word := range expectedWords {
		if _, exists := vectorizer.vocabulary[word]; !exists {
			t.Errorf("Ожидается, что слово '%s' будет в словаре, но оно отсутствует. Словарь: %v", word, vectorizer.vocabulary)
		}
	}

	expectedTags := []string{"backend", "go", "auth", "frontend", "css", "bug"}
	for _, tag := range expectedTags {
		if _, exists := vectorizer.tagMap[tag]; !exists {
			t.Errorf("Ожидается, что тег '%s' будет в маппинге, но он отсутствует. Тег-маппинг: %v", tag, vectorizer.tagMap)
		}
	}
}

// TestVectorizer_Tokenize тестирует токенизацию текста
func TestVectorizer_Tokenize(t *testing.T) {
	vectorizer := NewVectorizer()

	// Тестируем токенизацию с различными символами
	text := "Development API-interface for authentication (JWT)"
	tokens := vectorizer.tokenize(text)

	// Проверяем, что токены присутствуют (не обязательно в точном порядке)
	// Токенизация приводит к нижнему регистру и удаляет специальные символы
	requiredTokens := []string{"development", "api", "interface", "for", "authentication", "jwt"}

	// Создаем мапу для проверки наличия токенов
	tokenMap := make(map[string]bool)
	for _, token := range tokens {
		tokenMap[token] = true
	}

	for _, requiredToken := range requiredTokens {
		if !tokenMap[requiredToken] {
			t.Errorf("Ожидается, что токен '%s' будет в результатах токенизации. Полученные токены: %v", requiredToken, tokens)
		}
	}
}

// TestVectorizer_EmptyInputs тестирует поведение с пустыми входными данными
func TestVectorizer_EmptyInputs(t *testing.T) {
	vectorizer := NewVectorizer()

	// Тестируем пустой текст
	emptyTextVector := vectorizer.TextToVector("")
	if len(emptyTextVector) != 0 {
		// Вектор будет иметь длину словаря, но все значения должны быть 0
		for i, val := range emptyTextVector {
			if val != 0 {
				t.Errorf("В позиции %d ожидается 0 для пустого текста, получено: %f", i, val)
			}
		}
	}

	// Тестируем пустые теги
	emptyTagVector := vectorizer.TagsToVector([]string{})
	if len(emptyTagVector) != 0 {
		// Вектор будет иметь длину тег-маппинга, но все значения должны быть 0
		for i, val := range emptyTagVector {
			if val != 0 {
				t.Errorf("В позиции %d ожидается 0 для пустых тегов, получено: %f", i, val)
			}
		}
	}

	// Тестируем объединение пустых векторов
	combined := vectorizer.CombineVectors([]float64{}, []float64{})
	if len(combined) != 0 {
		t.Errorf("Ожидается пустой объединенный вектор, получено длину: %d", len(combined))
	}
}

// TestVectorizer_Getters тестирует методы получения словарей
func TestVectorizer_Getters(t *testing.T) {
	vectorizer := NewVectorizer()

	// Обучаем векторайзер
	tasks := []Task{
		{
			Title:       "Development of API",
			Tags:        []string{"backend", "Go"},
			ActualHours: 4.0,
		},
	}

	vectorizer.BuildVocabulary(tasks)

	// Проверяем методы получения словарей
	vocab := vectorizer.Vocabulary()
	tagMap := vectorizer.TagMap()

	// Проверяем, что возвращаемые словари содержат ожидаемые элементы
	if _, exists := vocab["development"]; !exists {
		t.Error("Ожидается, что 'development' будет в возвращаемом словаре")
	}

	if _, exists := tagMap["backend"]; !exists {
		t.Error("Ожидается, что 'backend' будет в возвращаемом тег-маппинге")
	}

	// Проверяем, что возвращаемые словари имеют правильный размер
	if len(vocab) != len(vectorizer.vocabulary) {
		t.Errorf("Размер возвращаемого словаря не совпадает: ожидается %d, получено %d",
			len(vectorizer.vocabulary), len(vocab))
	}

	if len(tagMap) != len(vectorizer.tagMap) {
		t.Errorf("Размер возвращаемого тег-маппинга не совпадает: ожидается %d, получено %d",
			len(vectorizer.tagMap), len(tagMap))
	}
}
