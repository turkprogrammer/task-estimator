package model

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"

	"task-estimator/internal/preprocessing"
	"task-estimator/internal/storage"
)

// DecisionTree represents a single decision tree in the forest
type DecisionTree struct {
	FeatureIndex int           // Index of the feature to split on
	Threshold    float64       // Threshold value for the split
	Left         *DecisionTree // Left subtree
	Right        *DecisionTree // Right subtree
	Value        float64       // Value if this is a leaf node
	IsLeaf       bool          // Whether this node is a leaf
}

// MarshalJSON provides custom JSON marshaling for DecisionTree
func (t *DecisionTree) MarshalJSON() ([]byte, error) {
	// Check for NaN values and replace them with 0
	threshold := t.Threshold
	if math.IsNaN(threshold) {
		threshold = 0.0
	}

	value := t.Value
	if math.IsNaN(value) {
		value = 0.0
	}

	return json.Marshal(&struct {
		FeatureIndex int           `json:"feature_index"`
		Threshold    float64       `json:"threshold"`
		Left         *DecisionTree `json:"left,omitempty"`
		Right        *DecisionTree `json:"right,omitempty"`
		Value        float64       `json:"value"`
		IsLeaf       bool          `json:"is_leaf"`
	}{
		FeatureIndex: t.FeatureIndex,
		Threshold:    threshold,
		Left:         t.Left,
		Right:        t.Right,
		Value:        value,
		IsLeaf:       t.IsLeaf,
	})
}

// UnmarshalJSON provides custom JSON unmarshaling for DecisionTree
func (t *DecisionTree) UnmarshalJSON(data []byte) error {
	aux := &struct {
		FeatureIndex int           `json:"feature_index"`
		Threshold    float64       `json:"threshold"`
		Left         *DecisionTree `json:"left"`
		Right        *DecisionTree `json:"right"`
		Value        float64       `json:"value"`
		IsLeaf       bool          `json:"is_leaf"`
	}{}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	t.FeatureIndex = aux.FeatureIndex
	t.Threshold = aux.Threshold
	t.Value = aux.Value
	t.IsLeaf = aux.IsLeaf

	if aux.Left != nil {
		t.Left = &DecisionTree{}
		leftData, err := json.Marshal(aux.Left)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(leftData, t.Left); err != nil {
			return err
		}
	}

	if aux.Right != nil {
		t.Right = &DecisionTree{}
		rightData, err := json.Marshal(aux.Right)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(rightData, t.Right); err != nil {
			return err
		}
	}

	return nil
}

// Model represents the Random Forest model
type Model struct {
	trees      []*DecisionTree           // Collection of decision trees
	vocab      map[string]int            // Vocabulary for text vectorization
	tagMap     map[string]int            // Tag mapping for vectorization
	vectorizer *preprocessing.Vectorizer // Text preprocessing
}

// NewModel creates a new instance of the model
func NewModel() *Model {
	return &Model{
		vectorizer: preprocessing.NewVectorizer(),
		vocab:      make(map[string]int),
		tagMap:     make(map[string]int),
		trees:      []*DecisionTree{},
	}
}

// Train trains the model on the provided tasks
func (m *Model) Train(tasks []storage.Task) error {
	if len(tasks) == 0 {
		return nil
	}

	// Build vocabulary from tasks
	m.vectorizer.BuildVocabulary(tasks)

	// Extract features and targets
	features := make([][]float64, len(tasks))
	targets := make([]float64, len(tasks))

	for i, task := range tasks {
		// Vectorize title and tags
		textVec := m.vectorizer.TextToVector(task.Title)
		tagVec := m.vectorizer.TagsToVector(task.Tags)
		featureVec := m.vectorizer.CombineVectors(textVec, tagVec)

		features[i] = featureVec
		targets[i] = task.ActualHours
	}

	// Split data into train and validation sets (80/20)
	trainFeatures, valFeatures, trainTargets, valTargets := m.splitTrainValidation(features, targets)

	// Create Random Forest with dynamic number of trees based on dataset size
	numTrees := m.getNumTrees(len(tasks))
	m.trees = make([]*DecisionTree, numTrees)

	for i := 0; i < numTrees; i++ {
		// Bootstrap sampling: sample with replacement
		bootFeatures := make([][]float64, len(trainFeatures))
		bootTargets := make([]float64, len(trainTargets))

		for j := 0; j < len(trainFeatures); j++ {
			idx := rand.Intn(len(trainFeatures))
			bootFeatures[j] = trainFeatures[idx]
			bootTargets[j] = trainTargets[idx]
		}

		// Train a decision tree on the bootstrap sample
		maxDepth := m.getMaxDepth(len(tasks)) // Dynamic max depth based on dataset size
		m.trees[i] = m.buildDecisionTree(bootFeatures, bootTargets, maxDepth)
	}

	// Calculate and print validation metrics
	if len(valFeatures) > 0 {
		predictions := make([]float64, len(valFeatures))
		for i, feature := range valFeatures {
			sum := 0.0
			for _, tree := range m.trees {
				sum += m.predictWithTree(tree, feature)
			}
			predictions[i] = sum / float64(len(m.trees))
		}

		mse := m.calculateMSE(valTargets, predictions)
		mae := m.calculateMAE(valTargets, predictions)
		rmse := math.Sqrt(mse)

		fmt.Printf("Training model with %d tasks (%d train, %d validation)...\n", len(tasks), len(trainFeatures), len(valFeatures))
		fmt.Printf("MAE on validation: %.2fh\n", mae)
		fmt.Printf("RMSE on validation: %.2fh\n", rmse)
	} else {
		fmt.Printf("Training model with %d tasks...\n", len(tasks))
	}

	// Store vocabularies for later use
	m.vocab = m.vectorizer.Vocabulary()
	m.tagMap = m.vectorizer.TagMap()

	return nil
}

// buildDecisionTree creates a decision tree using the training data
func (m *Model) buildDecisionTree(features [][]float64, targets []float64, maxDepth int) *DecisionTree {
	if maxDepth == 0 || len(features) == 0 {
		// Create a leaf node with the average of targets
		sum := 0.0
		for _, target := range targets {
			sum += target
		}
		return &DecisionTree{
			Value:  sum / float64(len(targets)),
			IsLeaf: true,
		}
	}

	// Find the best split
	featureIdx, threshold := m.findBestSplit(features, targets)

	if featureIdx == -1 {
		// No good split found, create a leaf
		sum := 0.0
		for _, target := range targets {
			sum += target
		}
		return &DecisionTree{
			Value:  sum / float64(len(targets)),
			IsLeaf: true,
		}
	}

	// Split the data
	var leftFeatures [][]float64
	var leftTargets []float64
	var rightFeatures [][]float64
	var rightTargets []float64

	for i, feature := range features {
		if feature[featureIdx] <= threshold {
			leftFeatures = append(leftFeatures, feature)
			leftTargets = append(leftTargets, targets[i])
		} else {
			rightFeatures = append(rightFeatures, feature)
			rightTargets = append(rightTargets, targets[i])
		}
	}

	// Recursively build left and right subtrees
	leftTree := m.buildDecisionTree(leftFeatures, leftTargets, maxDepth-1)
	rightTree := m.buildDecisionTree(rightFeatures, rightTargets, maxDepth-1)

	return &DecisionTree{
		FeatureIndex: featureIdx,
		Threshold:    threshold,
		Left:         leftTree,
		Right:        rightTree,
		IsLeaf:       false,
	}
}

// findBestSplit finds the best feature and threshold to split on
func (m *Model) findBestSplit(features [][]float64, targets []float64) (int, float64) {
	if len(features) == 0 || len(features[0]) == 0 {
		return -1, 0
	}

	bestFeatureIdx := -1
	bestThreshold := 0.0
	bestVariance := math.Inf(1) // Start with positive infinity

	numFeatures := len(features[0])

	// Try each feature
	for featureIdx := 0; featureIdx < numFeatures; featureIdx++ {
		// Get all unique values for this feature
		values := make([]float64, len(features))
		for i, feature := range features {
			values[i] = feature[featureIdx]
		}

		// Sort the values to try different thresholds
		sort.Float64s(values)

		// Try different thresholds between consecutive values
		for i := 0; i < len(values)-1; i++ {
			threshold := (values[i] + values[i+1]) / 2.0

			// Calculate variance after split
			var leftTargets, rightTargets []float64
			for j, feature := range features {
				if feature[featureIdx] <= threshold {
					leftTargets = append(leftTargets, targets[j])
				} else {
					rightTargets = append(rightTargets, targets[j])
				}
			}

			// Calculate weighted variance
			totalCount := float64(len(targets))
			leftCount := float64(len(leftTargets))
			rightCount := float64(len(rightTargets))

			leftVariance := m.calculateVariance(leftTargets)
			rightVariance := m.calculateVariance(rightTargets)

			weightedVariance := (leftCount/totalCount)*leftVariance + (rightCount/totalCount)*rightVariance

			if weightedVariance < bestVariance {
				bestVariance = weightedVariance
				bestFeatureIdx = featureIdx
				bestThreshold = threshold
			}
		}
	}

	return bestFeatureIdx, bestThreshold
}

// calculateVariance calculates the variance of a slice of values
func (m *Model) calculateVariance(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	// Calculate mean
	mean := 0.0
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))

	// Calculate variance
	variance := 0.0
	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(values))

	return variance
}

// Predict predicts the time for a new task
func (m *Model) Predict(title, description string, tags []string) float64 {
	if len(m.trees) == 0 {
		// If no model is trained, return a default value
		return 1.0
	}

	// Vectorize the input
	textVec := m.vectorizer.TextToVector(title + " " + description)
	tagVec := m.vectorizer.TagsToVector(tags)
	featureVec := m.vectorizer.CombineVectors(textVec, tagVec)

	// Get predictions from all trees and average them
	sum := 0.0
	for _, tree := range m.trees {
		sum += m.predictWithTree(tree, featureVec)
	}

	return sum / float64(len(m.trees))
}

// predictWithTree makes a prediction using a single decision tree
func (m *Model) predictWithTree(tree *DecisionTree, features []float64) float64 {
	if tree.IsLeaf {
		return tree.Value
	}

	if features[tree.FeatureIndex] <= tree.Threshold {
		return m.predictWithTree(tree.Left, features)
	} else {
		return m.predictWithTree(tree.Right, features)
	}
}

// Save saves the model to a file
func (m *Model) Save(path string) error {
	modelData := struct {
		Trees  []*DecisionTree `json:"trees"`
		Vocab  map[string]int  `json:"vocab"`
		TagMap map[string]int  `json:"tag_map"`
	}{
		Trees:  m.trees,
		Vocab:  m.vocab,
		TagMap: m.tagMap,
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(modelData)
}

// Load loads the model from a file
func (m *Model) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var modelData struct {
		Trees  []*DecisionTree `json:"trees"`
		Vocab  map[string]int  `json:"vocab"`
		TagMap map[string]int  `json:"tag_map"`
	}

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&modelData)
	if err != nil {
		return err
	}

	m.trees = modelData.Trees
	m.vocab = modelData.Vocab
	m.tagMap = modelData.TagMap
	m.vectorizer = preprocessing.NewVectorizer()

	return nil
}

// splitTrainValidation splits the data into train and validation sets
func (m *Model) splitTrainValidation(features [][]float64, targets []float64) ([][]float64, [][]float64, []float64, []float64) {
	if len(features) < 5 {
		// If we have less than 5 samples, don't split, use all for training
		return features, [][]float64{}, targets, []float64{}
	}

	// Create indices and shuffle them
	indices := make([]int, len(features))
	for i := range indices {
		indices[i] = i
	}

	rand.Shuffle(len(indices), func(i, j int) {
		indices[i], indices[j] = indices[j], indices[i]
	})

	// Calculate split point (20% for validation)
	splitPoint := int(float64(len(features)) * 0.8)

	trainFeatures := make([][]float64, splitPoint)
	trainTargets := make([]float64, splitPoint)
	valFeatures := make([][]float64, len(features)-splitPoint)
	valTargets := make([]float64, len(features)-splitPoint)

	for i, idx := range indices {
		if i < splitPoint {
			trainFeatures[i] = features[idx]
			trainTargets[i] = targets[idx]
		} else {
			valFeatures[i-splitPoint] = features[idx]
			valTargets[i-splitPoint] = targets[idx]
		}
	}

	return trainFeatures, valFeatures, trainTargets, valTargets
}

// calculateMSE calculates the mean squared error
func (m *Model) calculateMSE(actual, predicted []float64) float64 {
	if len(actual) != len(predicted) {
		return 0
	}

	sum := 0.0
	for i := 0; i < len(actual); i++ {
		diff := actual[i] - predicted[i]
		sum += diff * diff
	}

	return sum / float64(len(actual))
}

// calculateMAE calculates the mean absolute error
func (m *Model) calculateMAE(actual, predicted []float64) float64 {
	if len(actual) != len(predicted) {
		return 0
	}

	sum := 0.0
	for i := 0; i < len(actual); i++ {
		diff := math.Abs(actual[i] - predicted[i])
		sum += diff
	}

	return sum / float64(len(actual))
}

// getNumTrees returns the number of trees based on dataset size
func (m *Model) getNumTrees(numTasks int) int {
	if numTasks < 20 {
		return 50 // Smaller number of trees for small datasets to prevent overfitting
	} else if numTasks < 50 {
		return 75
	} else {
		return 100
	}
}

// getMaxDepth returns the maximum depth based on dataset size
func (m *Model) getMaxDepth(numTasks int) int {
	if numTasks < 20 {
		return 5 // Smaller depth for small datasets to prevent overfitting
	} else if numTasks < 50 {
		return 7
	} else {
		return 10
	}
}
