package handler

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"session-17/model"
	"session-17/repository"
	"session-17/service"
)

type AssignmentHandler struct {
	AssignmentService service.AssignmentService
	SubmissionService service.SubmissionService
	Templates         *template.Template
	Repository        repository.Repository
}

func NewAssignmentHandler(
	svc service.AssignmentService,
	subSvc service.SubmissionService,
	tpl *template.Template,
	repo repository.Repository,
) *AssignmentHandler {
	return &AssignmentHandler{
		AssignmentService: svc,
		SubmissionService: subSvc,
		Templates:         tpl,
		Repository:        repo,
	}
}

func (h *AssignmentHandler) List(w http.ResponseWriter, r *http.Request) {
	assignments, err := h.AssignmentService.GetAllAssignments()
	if err != nil {
		http.Error(w, "Error fetching assignments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Assignments": assignments,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Templates.ExecuteTemplate(w, "assignment", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *AssignmentHandler) SubmitView(w http.ResponseWriter, r *http.Request) {
	assignmentIDStr := r.URL.Query().Get("assignment_id")
	assignmentID, err := strconv.Atoi(assignmentIDStr)
	if err != nil {
		http.Error(w, "Invalid assignment ID", http.StatusBadRequest)
		return
	}

	assignment, err := h.AssignmentService.GetAssignmentByID(assignmentID)
	if err != nil {
		http.Error(w, "Assignment not found: "+err.Error(), http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Assignment": assignment,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Templates.ExecuteTemplate(w, "submission_form", data); err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *AssignmentHandler) SubmitAssignment(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		http.Error(w, "parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	assignmentIDStr := r.FormValue("assignment_id")
	if assignmentIDStr == "" {
		http.Error(w, "assignment_id required", http.StatusBadRequest)
		return
	}
	assignmentID, err := strconv.Atoi(assignmentIDStr)
	if err != nil {
		http.Error(w, "invalid assignment_id", http.StatusBadRequest)
		return
	}

	// TODO: ambil userID dari session
	userID := 1

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file missing: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		http.Error(w, "mkdir uploads: "+err.Error(), http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("submission_u%d_a%d_%d%s", userID, assignmentID, time.Now().UnixNano(), ext)
	dstPath := filepath.Join("uploads", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "save file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Simpan via repository
	if err := h.Repository.SubmissionRepo.Create(&model.Submission{
		StudentID:    userID,
		AssignmentID: assignmentID,
		FileURL:      "/uploads/" + filename,
		SubmittedAt:  time.Now(),
		Status:       "submitted",
	}); err != nil {
		http.Error(w, "save submission: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/user/success-submit", http.StatusSeeOther)
}

// SuccessSubmit render halaman sukses
func (h *AssignmentHandler) SuccessSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Templates.ExecuteTemplate(w, "success_submit", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// SubmissionList: daftar semua pengumpulan (halaman penilaian)
func (h *AssignmentHandler) SubmissionList(w http.ResponseWriter, r *http.Request) {
	list, err := h.Repository.SubmissionRepo.GetAllWithStudentAndAssignment()
	if err != nil {
		http.Error(w, "fetch submissions: "+err.Error(), http.StatusInternalServerError)
		return
	}
	assignments, err := h.Repository.AssignmentRepo.FindAll()
	if err != nil {
		http.Error(w, "fetch assignments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Submissions": list,
		"Assignments": assignments,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Templates.ExecuteTemplate(w, "submission_list", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GradePage: halaman utama penilaian (upload + tabel pengumpulan)
func (h *AssignmentHandler) GradePage(w http.ResponseWriter, r *http.Request) {
	list, err := h.Repository.SubmissionRepo.GetAllWithStudentAndAssignment()
	if err != nil {
		http.Error(w, "fetch submissions: "+err.Error(), http.StatusInternalServerError)
		return
	}
	assignments, err := h.Repository.AssignmentRepo.FindAll()
	if err != nil {
		http.Error(w, "fetch assignments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Submissions": list,
		"Assignments": assignments,
		"Title":       "Halaman Penilaian",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Templates.ExecuteTemplate(w, "grade_page", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GradeSubmissionView: form penilaian
func (h *AssignmentHandler) GradeSubmissionView(w http.ResponseWriter, r *http.Request) {
	studentID, _ := strconv.Atoi(r.URL.Query().Get("student_id"))
	assignmentID, _ := strconv.Atoi(r.URL.Query().Get("assignment_id"))

	sub, err := h.Repository.SubmissionRepo.FindByStudentAndAssignment(studentID, assignmentID)
	if err != nil {
		http.Error(w, "find submission: "+err.Error(), http.StatusNotFound)
		return
	}

	// data minimal untuk template
	data := map[string]interface{}{
		"StudentID":       studentID,
		"AssignmentID":    assignmentID,
		"Submission":      sub,
		"StudentName":     sub.StudentName,
		"AssignmentTitle": sub.AssignmentTitle,
	}
	if err := h.Templates.ExecuteTemplate(w, "grade_form", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GradeSubmission: simpan nilai
func (h *AssignmentHandler) GradeSubmission(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	studentID, _ := strconv.Atoi(r.FormValue("student_id"))
	assignmentID, _ := strconv.Atoi(r.FormValue("assignment_id"))
	gradeStr := r.FormValue("grade")

	var grade float64
	if g, err := strconv.ParseFloat(gradeStr, 64); err == nil {
		grade = g
	} else {
		http.Error(w, "invalid grade", http.StatusBadRequest)
		return
	}

	sub := &model.Submission{
		StudentID:    studentID,
		AssignmentID: assignmentID,
		Grade:        &grade,
	}
	if err := h.Repository.SubmissionRepo.UpdateGrade(sub); err != nil {
		http.Error(w, "update grade: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/user/submissions", http.StatusSeeOther)
}


