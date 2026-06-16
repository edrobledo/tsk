package storage

import (
	"encoding/csv"
	"os"
	"strconv"
	"time"

	"github.com/edrobledo/tsk/internal/todo"
)

// Exports a list of tasks to a specified file in CSV format
func ExportToCSV(filename string, tasks []todo.Task, delimiter rune) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = delimiter
	defer writer.Flush()

	header := []string{"ID", "Title", "Created On", "Completed"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, task := range tasks {
		row := []string{
			strconv.Itoa(task.ID),
			task.Title,
			task.Created.Local().Format(time.RFC3339Nano),
			strconv.FormatBool(task.Completed),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}
