package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"session-17/database"
	"session-17/handler"
	"session-17/repository"
	"session-17/router"
	"session-17/service"
)

func main() {
	// Daftarkan fungsi custom
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}

	var templates = template.Must(
		template.New("").Funcs(funcMap).ParseGlob("views/**/*.html"),
	)

	db, err := database.InitDB()
	if err != nil {
		panic(err)
	}

	for _, t := range templates.Templates() {
		fmt.Println("template:", t.Name())
	}

	// Buat repository container
	repositoryContainer := repository.NewRepository(db)

	// Buat service container
	serviceContainer := service.NewService(repositoryContainer)

	// Buat handler dengan semua parameter
	h := handler.NewHandler(serviceContainer, templates, repositoryContainer)

	// Buat router
	r := router.NewRouter(h)

	fmt.Println("server running on port 8081")
	if err := http.ListenAndServe(":8081", r); err != nil {
		log.Fatal(err)
	}
}
