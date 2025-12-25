package cmd

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/cobra"

	"task-estimator/internal/storage"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task to the history",
	Long: `Add a task with title, tags, and actual time spent to the history.
This data will be used to train the prediction model.`,
	Run: func(cmd *cobra.Command, args []string) {
		title, _ := cmd.Flags().GetString("title")
		tagsStr, _ := cmd.Flags().GetString("tags")
		actualHours, _ := cmd.Flags().GetFloat64("actual-hours")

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

		task := storage.Task{
			Title:       title,
			Tags:        tags,
			ActualHours: actualHours,
		}

		store, err := storage.NewTaskStore(cfg.TasksFile)
		if err != nil {
			log.Fatalf("Error creating task store: %v", err)
		}

		err = store.Add(task)
		if err != nil {
			log.Fatalf("Error adding task: %v", err)
		}

		fmt.Printf("Added task: %s\n", task.Title)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().String("title", "", "Title of the task")
	addCmd.Flags().String("tags", "", "Comma-separated list of tags (e.g., backend,Go,auth)")
	addCmd.Flags().Float64("actual-hours", 0, "Actual hours spent on the task")

	if err := addCmd.MarkFlagRequired("title"); err != nil {
		log.Fatal(err)
	}
}
