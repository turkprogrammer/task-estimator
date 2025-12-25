package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"task-estimator/internal/model"
	"task-estimator/internal/storage"
)

// estimateCmd represents the estimate command
var estimateCmd = &cobra.Command{
	Use:   "estimate",
	Short: "Estimate time for a new task",
	Long: `Estimate how long a task will take based on title and tags.
The model must be trained before making estimates.`,
	Run: func(cmd *cobra.Command, args []string) {
		title, _ := cmd.Flags().GetString("title")
		tagsStr, _ := cmd.Flags().GetString("tags")

		if title == "" {
			log.Fatal("Title is required")
		}

		var tags []string
		if tagsStr != "" {
			tags = strings.Split(tagsStr, ",")
			// Trim spaces from tag values
			for i, tag := range tags {
				tags[i] = strings.TrimSpace(tag)
			}
		}

		// Check if model file exists
		if _, err := os.Stat(cfg.ModelFile); os.IsNotExist(err) {
			log.Fatal("Model file does not exist. Run 'train' command first.")
		}

		// Load the stored vocabularies
		modelInstance := &model.Model{}
		err := modelInstance.Load(cfg.ModelFile)
		if err != nil {
			log.Fatalf("Error loading model: %v", err)
		}

		// Load the tasks to retrain the model with current data
		store, err := storage.NewTaskStore(cfg.TasksFile)
		if err != nil {
			log.Fatalf("Error creating task store: %v", err)
		}

		tasks, err := store.List()
		if err != nil {
			log.Fatalf("Error loading tasks: %v", err)
		}

		if len(tasks) == 0 {
			log.Fatal("No tasks available for training. Add some tasks first.")
		}

		// Retrain the model with the current tasks to get the Random Forest
		err = modelInstance.Train(tasks)
		if err != nil {
			log.Fatalf("Error retraining model: %v", err)
		}

		// Make prediction
		prediction := modelInstance.Predict(title, "", tags)

		fmt.Printf("Estimated time: %.2f hours\n", prediction)
	},
}

func init() {
	rootCmd.AddCommand(estimateCmd)

	estimateCmd.Flags().String("title", "", "Title of the task to estimate")
	estimateCmd.Flags().String("tags", "", "Comma-separated list of tags (e.g., backend,Go,auth)")

	if err := estimateCmd.MarkFlagRequired("title"); err != nil {
		log.Fatal(err)
	}
}
