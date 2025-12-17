package model

import "time"

type Submission struct {
	Model
	StudentID       int
	AssignmentID    int
	SubmittedAt     time.Time
	FileURL         string
	Status          string
	Grade           *float64
	// Field untuk hasil JOIN (opsional, boleh kosong)
	StudentName     string
	AssignmentTitle string
}
