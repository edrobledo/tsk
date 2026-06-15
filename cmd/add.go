/*
Copyright © 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>
*/
package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/edrobledo/tsk/internal/storage"
	"github.com/edrobledo/tsk/internal/todo"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Args:  cobra.MinimumNArgs(1),
	Short: "Adds a new task to the list",
	Long:  `tsk add "your task title" any extra argument`,
	RunE: func(cmd *cobra.Command, args []string) error {
		storage := storage.FileStorage{FilePath: storage.DEFAULT_DATA_FILE}
		tasks, err := storage.Load()
		if err != nil {
			return err
		}

		title := strings.Join(args, " ")
		id := len(tasks) + 1
		newTask := todo.New(id, title)
		tasks = append(tasks, newTask)
		err = storage.Save(tasks)
		if err == nil {
			fmt.Printf("✨ [%d] %s\n", id, title)
		}
		return err

	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
