package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"

	"task-estimator/internal/model"
	"task-estimator/internal/storage"
)

// trainCmd represents the train command
var trainCmd = &cobra.Command{
	Use:   "train",
	Short: "Train the prediction model",
	Long: `Train the Random Forest model using the historical task data.
The trained model will be saved for future estimations.`,
	Run: func(cmd *cobra.Command, args []string) {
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

		// Create and train the model
		modelInstance := model.NewModel()

		err = modelInstance.Train(tasks)
		if err != nil {
			log.Fatalf("Error training model: %v", err)
		}

		err = modelInstance.Save(cfg.ModelFile)
		if err != nil {
			log.Fatalf("Error saving model: %v", err)
		}

		fmt.Println("Model training completed and saved.")
	},
}

func init() {
	rootCmd.AddCommand(trainCmd)
}
