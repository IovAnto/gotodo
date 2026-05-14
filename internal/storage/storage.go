package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/IovAnto/gotodo/internal/todo"
)

type Storage struct {
	activePath  string
	deletedPath string
}

func New() (*Storage, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(configDir, "gotodo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	return &Storage{
		activePath:  filepath.Join(dir, "todos.json"),
		deletedPath: filepath.Join(dir, "deleted_todos.json"),
	}, nil
}

func (s *Storage) Load() ([]todo.Todo, error) {
	data, err := os.ReadFile(s.activePath)
	if os.IsNotExist(err) {
		return []todo.Todo{}, nil
	}
	if err != nil {
		return nil, err
	}

	var todos []todo.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

func (s *Storage) Save(todos []todo.Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.activePath, data, 0644)
}

func (s *Storage) LoadDeleted() ([]todo.DeletedTodo, error) {
	data, err := os.ReadFile(s.deletedPath)
	if os.IsNotExist(err) {
		return []todo.DeletedTodo{}, nil
	}
	if err != nil {
		return nil, err
	}

	var deleted []todo.DeletedTodo
	if err := json.Unmarshal(data, &deleted); err != nil {
		return nil, err
	}

	return deleted, nil
}

func (s *Storage) SaveDeleted(deleted []todo.DeletedTodo) error {
	data, err := json.MarshalIndent(deleted, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.deletedPath, data, 0644)
}
