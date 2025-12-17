package router

import (
	"net/http"
	"session-17/handler"

	"github.com/go-chi/chi/v5"
)

func NewRouter(handler handler.Handler) *chi.Mux {
	r := chi.NewRouter()

	// Auth
	r.Get("/login", handler.HandlerAuth.LoginView)
	r.Post("/login", handler.HandlerAuth.Login)
	r.Post("/logout", handler.HandlerAuth.Logout)

	// Menu user
	r.Route("/user", func(r chi.Router) {
		// Home
		r.Get("/home", handler.HandlerMenu.Home)

		// Tugas
		r.Get("/assignments", handler.AssignmentHandler.List)
		r.Get("/submit-form", handler.AssignmentHandler.SubmitView)
		r.Post("/submit-assignment", handler.AssignmentHandler.SubmitAssignment)
		r.Get("/success-submit", handler.AssignmentHandler.SuccessSubmit)

		// Penilaian
		r.Get("/grade", handler.AssignmentHandler.GradePage)        // halaman utama penilaian
		r.Get("/penilaian", handler.AssignmentHandler.SubmissionList)
		r.Get("/submissions", handler.AssignmentHandler.SubmissionList)
		r.Get("/grade-form", handler.AssignmentHandler.GradeSubmissionView)
		r.Post("/grade-submission", handler.AssignmentHandler.GradeSubmission)
	})

	// Static
	fs := http.FileServer(http.Dir("public"))
	r.Handle("/public/*", http.StripPrefix("/public/", fs))

	fsUploads := http.FileServer(http.Dir("uploads"))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fsUploads))

	return r
}