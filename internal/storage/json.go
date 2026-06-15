package storage

import (
	"encoding/json"
	"os"

	"github.com/edrobledo/tsk/internal/todo"
)

type FileStorage struct {
	FilePath string
}

const DEFAULT_DATA_FILE = "data.json"

func (fs *FileStorage) Load() ([]todo.Task, error) {
	_, err := os.Stat(fs.FilePath)
	if err != nil && os.IsNotExist(err) {
		return []todo.Task{}, nil
	}
	data, err := os.ReadFile(fs.FilePath)
	if err != nil {
		return nil, err
	}
	var tasks []todo.Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func (fs *FileStorage) Save(tasks []todo.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fs.FilePath, data, 0644)
}
