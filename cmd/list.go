/*
Copyright © 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/edrobledo/tsk/internal/storage"
	"github.com/edrobledo/tsk/internal/todo"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list tasks. Only pending by default",
	Long: `lists [--show filter] 
where filter can be either 'pending', 'done' or 'all'
also a short version of --show is -s and the short version of filter can be p, d or a respectively 
	`,
	RunE: func(cmd *cobra.Command, args []string) error {
		storage := storage.FileStorage{FilePath: storage.DEFAULT_DATA_FILE}
		tasks, err := storage.Load()
		if err != nil {
			return err
		}
		showAllFlag, err := cmd.Flags().GetBool("all")
		if err != nil {
			return err
		}

		var done []todo.Task
		var todo []todo.Task

		for _, task := range tasks {
			if task.Completed {
				done = append(done, task)
			} else {
				todo = append(todo, task)
			}
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		if len(todo) == 0 {
			fmt.Println("All done!")
		} else {
			for _, task := range todo {
				fmt.Fprintln(w, getTabbedString(task))
			}
		}

		if showAllFlag {
			fmt.Println()
			for _, task := range done {
				fmt.Fprintln(w, getTabbedString(task))
			}
		}

		w.Flush()
		return nil
	},
}

func getTabbedString(task todo.Task) string {
	check := " "
	if task.Completed {
		check = "*"
	}
	return fmt.Sprintf("%d\t%s\t[%s]", task.ID, task.Title, check)
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolP("all", "a", false, "Show all tasks including done")
}
