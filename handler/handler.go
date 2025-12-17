package handler

import (
	"html/template"
	"session-17/repository"
	"session-17/service"
)

type Handler struct {
	HandlerAuth       AuthHandler
	HandlerMenu       MenuHandler
	AssignmentHandler *AssignmentHandler
}

func NewHandler(s service.Service, templates *template.Template, repo repository.Repository) Handler {
	return Handler{
		HandlerAuth:       NewAuthHandler(s.AuthService, templates),
		HandlerMenu:       NewMenuHandler(templates),
		AssignmentHandler: NewAssignmentHandler(s.AssignmentService, s.SubmissionService, templates, repo),
	}
}
