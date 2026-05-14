package todo

import (
	"time"

	"github.com/google/uuid"
)

type Priority int

const (
	PriorityLow Priority = iota
	PriorityMedium
	PriorityHigh
)

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "med"
	case PriorityHigh:
		return "high"
	default:
		return "low"
	}
}

type Todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  Priority  `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}

type DeletedTodo struct {
	Todo      Todo      `json:"todo"`
	DeletedAt time.Time `json:"deleted_at"`
}

func New(title string, priority Priority) Todo {
	return Todo{
		ID:        uuid.New().String(),
		Title:     title,
		Done:      false,
		Priority:  priority,
		CreatedAt: time.Now(),
	}
}

func NewDeleted(t Todo) DeletedTodo {
	return DeletedTodo{
		Todo:      t,
		DeletedAt: time.Now(),
	}
}
