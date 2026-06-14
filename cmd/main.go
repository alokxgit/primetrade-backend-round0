package main

import (
	"log/slog"
	"net/http"

	"github.com/alokxgit/library/internal/config"
	authHandler "github.com/alokxgit/library/internal/http/handlers/auth"
	bookHandler "github.com/alokxgit/library/internal/http/handlers/books"
	userHandler "github.com/alokxgit/library/internal/http/handlers/users"
	"github.com/alokxgit/library/internal/http/routes"
	"github.com/alokxgit/library/internal/storage/postgresql"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {

	cfg := config.MustLoad()
	

	
	// setups database
	conn,err := postgresql.Connect(cfg.DBConfig)
	if err != nil {
		return 
	}
	slog.Info("database: postgresql connected successfully")

	// initialises each resources repo
	userRepo := postgresql.NewUserRepo(conn)
	bookRepo := postgresql.NewBookRepo(conn)

	// initialises each resources handler
	authHandler := authHandler.NewAuthHandler(userRepo)
	userHandler := userHandler.NewUserHandler(userRepo)
	bookHandler := bookHandler.NewBookHandler(bookRepo)

	

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Mount("/auth",routes.AuthRoutes(authHandler))
	r.Mount("/user", routes.UserRoutes(userHandler))
	r.Mount("/books", routes.BookRoutes(bookHandler))

	http.ListenAndServe(cfg.HttpServerConfig.Port, r)
}


