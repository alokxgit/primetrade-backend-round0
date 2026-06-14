package main

import (
	"log/slog"
	"net/http"

	"github.com/alokxgit/library/internal/config"
	"github.com/alokxgit/library/internal/http/handlers/books"
	"github.com/alokxgit/library/internal/http/routes"
	"github.com/alokxgit/library/internal/storage/postgresql"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {

	cfg, err := config.MustLoad()
	if err != nil {
		return
	}

	// setups database
	conn,err := postgresql.Connect(cfg.DBConfig)
	if err != nil {
		return 
	}
	slog.Info("database: postgresql connected successfully")

	bookRepo := postgresql.NewBookRepo(conn)
	bookHandler := books.NewBookHandler(bookRepo)
	routes.BookRoutes(*bookHandler)
	

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Mount("/books", BookRoutes())

	http.ListenAndServe(cfg.HttpServerConfig.Port, r)
}


func BookRoutes() chi.Router {
	r := chi.NewRouter()
	bookHandler := books.BookHandler{}
	r.Get("/", bookHandler.ListBooks)
	r.Post("/",bookHandler.CreateBook)
	r.Get("/{id}",bookHandler.GetBook)
	r.Put("/{id}",bookHandler.UpdateBook)
	r.Delete("/id",bookHandler.DeleteBook)
	return r
}
