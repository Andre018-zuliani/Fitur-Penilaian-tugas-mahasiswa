package repository

import (
	"context"
	"session-17/database"
	"session-17/model"
)

type SubmissionRepo interface {
	CountByStudentAndAssignment(studentID, assignmentID int) (int64, error)
	Create(submission *model.Submission) error
	GetAllWithStudentAndAssignment() ([]model.Submission, error)
	FindByStudentAndAssignment(studentID, assignmentID int) (*model.Submission, error)
	UpdateGrade(sub *model.Submission) error
}

type submissionRepo struct {
	db database.PgxIface
}

func NewSubmissionRepo(db database.PgxIface) SubmissionRepo {
	return &submissionRepo{db: db}
}

func (r *submissionRepo) CountByStudentAndAssignment(studentID, assignmentID int) (int64, error) {
	row := r.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM submissions WHERE student_id=$1 AND assignment_id=$2`,
		studentID, assignmentID,
	)
	var c int64
	err := row.Scan(&c)
	return c, err
}

func (r *submissionRepo) Create(sub *model.Submission) error {
	return r.db.QueryRow(context.Background(),
		`INSERT INTO submissions (assignment_id, student_id, file_url, submitted_at, status, created_at, updated_at)
         VALUES ($1,$2,$3,$4,$5, NOW(), NOW())
         RETURNING id`,
		sub.AssignmentID, sub.StudentID, sub.FileURL, sub.SubmittedAt, sub.Status,
	).Scan(&sub.ID)
}

func (r *submissionRepo) GetAllWithStudentAndAssignment() ([]model.Submission, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT s.id, s.assignment_id, s.student_id, s.file_url, s.submitted_at, s.status, s.grade,
                u.name AS student_name, a.title AS assignment_title
           FROM submissions s
           JOIN users u ON u.id = s.student_id
           JOIN assignments a ON a.id = s.assignment_id
           ORDER BY s.submitted_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Submission
	for rows.Next() {
		var s model.Submission
		if err := rows.Scan(
			&s.ID, &s.AssignmentID, &s.StudentID, &s.FileURL, &s.SubmittedAt, &s.Status, &s.Grade,
			&s.StudentName, &s.AssignmentTitle,
		); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func (r *submissionRepo) FindByStudentAndAssignment(studentID, assignmentID int) (*model.Submission, error) {
	var s model.Submission
	err := r.db.QueryRow(context.Background(),
		`SELECT id, assignment_id, student_id, file_url, submitted_at, status, grade
           FROM submissions
          WHERE student_id=$1 AND assignment_id=$2`,
		studentID, assignmentID,
	).Scan(&s.ID, &s.AssignmentID, &s.StudentID, &s.FileURL, &s.SubmittedAt, &s.Status, &s.Grade)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *submissionRepo) UpdateGrade(sub *model.Submission) error {
	_, err := r.db.Exec(context.Background(),
		`UPDATE submissions SET grade=$1, updated_at=NOW()
          WHERE student_id=$2 AND assignment_id=$3`,
		sub.Grade, sub.StudentID, sub.AssignmentID,
	)
	return err
}
