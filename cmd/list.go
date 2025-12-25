package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"

	"task-estimator/internal/storage"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks in the history",
	Long:  `Display all tasks stored in the history with their details.`,
	Run: func(cmd *cobra.Command, args []string) {
		store, err := storage.NewTaskStore(cfg.TasksFile)
		if err != nil {
			log.Fatalf("Error creating task store: %v", err)
		}

		tasks, err := store.List()
		if err != nil {
			log.Fatalf("Error listing tasks: %v", err)
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return
		}

		fmt.Printf("Found %d tasks:\n", len(tasks))
		fmt.Println("ID\t\t\tTitle\t\t\tTags\t\t\tHours\tCreated")
		fmt.Println("--\t\t\t-----\t\t\t----\t\t\t-----\t-------")

		for _, task := range tasks {
			fmt.Printf("%s\t%s\t%v\t%.2f\t%s\n",
				task.ID[:8],
				task.Title,
				task.Tags,
				task.ActualHours,
				task.CreatedAt.Format("2006-01-02 15:04"))
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
