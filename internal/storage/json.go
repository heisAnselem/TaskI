package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heisAnselem/TaskI/internal/task"
)

type JSONStore struct{}

// getFilePath finds the absolute path for the JSON file in the current directory.
func getFilePath(filename string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filename), nil
}

func (s *JSONStore) ReadTask() ([]task.Task, error) {
	path, err := getFilePath("tasks.json")
	if err != nil {
		return nil, fmt.Errorf("failed to get file path: %w", err)
	}

	f, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// if file does not exist , creates empty task slice
			return []task.Task{}, nil
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if len(f) == 0 {
		//file exists but no content
		return []task.Task{}, nil
	}
	task := []task.Task{}
	err = json.Unmarshal(f, &task)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return task, nil
}
func (s *JSONStore) WriteTask(task []task.Task) error {
	path, err := getFilePath("tasks.json")
	if err != nil {
		return fmt.Errorf("failed to get file path: %w", err)
	}
	data, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to format JSON: %w", err)
	}
	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}
