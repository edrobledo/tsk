/*
Copyright © 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>
*/
package cmd

import (
	"fmt"
	"strconv"

	"github.com/edrobledo/tsk/internal/storage"
	"github.com/spf13/cobra"
)

// doneCmd represents the done command
var doneCmd = &cobra.Command{
	Use:   "done <id>",
	Args:  cobra.ExactArgs(1),
	Short: "Marks a task as done (completed)",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		storage := storage.FileStorage{FilePath: storage.DEFAULT_DATA_FILE}
		tasks, err := storage.Load()
		if err != nil {
			return err
		}

		var foundIndex int
		found := false
		for index, task := range tasks {
			if task.ID == id {
				foundIndex = index
				found = true
				break
			}
		}

		if !found {
			fmt.Printf("Task %d not found\n", id)
			return nil
		}

		tasks[foundIndex].Completed = true
		err = storage.Save(tasks)
		if err == nil {
			fmt.Printf("%d %s   [*]\n", id, tasks[foundIndex].Title)
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
