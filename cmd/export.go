/*
Copyright © 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>
*/
package cmd

import (
	"github.com/edrobledo/tsk/internal/storage"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export <filename>",
	Args:  cobra.ExactArgs(1),
	Short: "Exports the current list to a CSV file",
	RunE: func(cmd *cobra.Command, args []string) error {
		fileStorage := storage.FileStorage{FilePath: storage.DEFAULT_DATA_FILE}
		tasks, err := fileStorage.Load()
		if err != nil {
			return err
		}

		filename := args[0]
		delimiter, err := cmd.Flags().GetString("delimiter")
		if err != nil {
			return err
		}

		err = storage.ExportToCSV(filename, tasks, []rune(delimiter)[0])
		return err
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringP("delimiter", "d", ",", "Custom delimiter for the CSV file")
}
