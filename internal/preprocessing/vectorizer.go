package preprocessing

import (
	"regexp"
	"strings"

	"task-estimator/internal/storage"
)

// Vectorizer handles text preprocessing and vectorization
type Vectorizer struct {
	vocabulary map[string]int // word -> index mapping
	tagMap     map[string]int // tag -> index mapping
}

// NewVectorizer creates a new vectorizer instance
func NewVectorizer() *Vectorizer {
	return &Vectorizer{
		vocabulary: make(map[string]int),
		tagMap:     make(map[string]int),
	}
}

// BuildVocabulary builds the vocabulary from a set of tasks
func (v *Vectorizer) BuildVocabulary(tasks []storage.Task) {
	// Collect all unique words from titles and descriptions
	wordSet := make(map[string]bool)
	tagSet := make(map[string]bool)

	for _, task := range tasks {
		// Process title
		words := v.tokenize(task.Title)
		for _, word := range words {
			wordSet[word] = true
		}

		// Process description
		words = v.tokenize(task.Description)
		for _, word := range words {
			wordSet[word] = true
		}

		// Process tags - convert to lowercase for consistency
		for _, tag := range task.Tags {
			tagSet[strings.ToLower(tag)] = true
		}
	}

	// Create vocabulary mapping
	i := 0
	for word := range wordSet {
		v.vocabulary[word] = i
		i++
	}

	// Create tag mapping
	i = 0
	for tag := range tagSet {
		v.tagMap[tag] = i
		i++
	}
}

// TextToVector converts text to a numerical vector using bag-of-words
func (v *Vectorizer) TextToVector(text string) []float64 {
	words := v.tokenize(text)
	vector := make([]float64, len(v.vocabulary))

	for _, word := range words {
		if idx, exists := v.vocabulary[word]; exists {
			vector[idx]++
		}
	}

	return vector
}

// TagsToVector converts tags to a numerical vector using one-hot encoding
func (v *Vectorizer) TagsToVector(tags []string) []float64 {
	vector := make([]float64, len(v.tagMap))

	for _, tag := range tags {
		// Convert tag to lowercase for consistency with vocabulary
		lowerTag := strings.ToLower(tag)
		if idx, exists := v.tagMap[lowerTag]; exists {
			vector[idx] = 1.0
		}
	}

	return vector
}

// CombineVectors combines text and tag vectors into a single feature vector
func (v *Vectorizer) CombineVectors(textVec, tagVec []float64) []float64 {
	vector := make([]float64, len(textVec)+len(tagVec))

	copy(vector, textVec)
	copy(vector[len(textVec):], tagVec)

	return vector
}

// tokenize splits text into individual words, converting to lowercase and removing special characters
func (v *Vectorizer) tokenize(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Remove special characters and split into words
	re := regexp.MustCompile(`[^\w\s]`)
	text = re.ReplaceAllString(text, " ")

	words := strings.Fields(text)

	// Filter out empty strings
	var result []string
	for _, word := range words {
		if word != "" {
			result = append(result, word)
		}
	}

	return result
}

// Vocabulary returns the vocabulary map
func (v *Vectorizer) Vocabulary() map[string]int {
	return v.vocabulary
}

// TagMap returns the tag mapping
func (v *Vectorizer) TagMap() map[string]int {
	return v.tagMap
}
