package main

import (
	"log"
	"net/http"
	"os"

	"Bouwtje-lopen/internal/notitie"
	"Bouwtje-lopen/internal/project"
	"Bouwtje-lopen/internal/user"
	"Bouwtje-lopen/internal/woning"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(
		postgres.Open(os.Getenv("DATABASE_URL")),
		&gorm.Config{TranslateError: true},
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(
		&user.UserDBO{},
		&woning.WoningDBO{},
		&notitie.NotitieDBO{},
		&project.ProjectDBO{},
	); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	registerResource(mux, "/users", user.NewHandler(user.NewService(user.NewPostgresRepository(db))))
	registerResource(mux, "/notities", notitie.NewHandler(notitie.NewService(notitie.NewPostgresRepository(db))))
	registerResource(mux, "/projects", project.NewHandler(project.NewService(project.NewPostgresRepository(db))))
	registerResource(mux, "/woningen", woning.NewHandler(woning.NewService(woning.NewPostgresRepository(db))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func registerResource(mux *http.ServeMux, path string, handler http.Handler) {
	mux.Handle(path, handler)
	mux.Handle(path+"/", handler)
}
