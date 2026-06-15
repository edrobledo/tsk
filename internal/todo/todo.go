package todo

import (
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Created   time.Time `json:"created"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
}

func New(id int, title string) Task {
	return Task{id, time.Now(), title, false}
}
