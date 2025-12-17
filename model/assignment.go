package model

import "time"

type Assignment struct {
	Model
	Title       string
	Description string
	Deadline    time.Time
}
