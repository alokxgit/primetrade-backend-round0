package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/alokxgit/library/internal/http/handlers/books"
)

func BookRoutes(bookHandler *books.BookHandler) chi.Router {
	r := chi.NewRouter()

	r.Get("/", bookHandler.ListBooks)
	r.Get("/{id}",bookHandler.GetBook)
	r.Post("/",bookHandler.CreateBook)
	r.Put("/{id}",bookHandler.UpdateBook)
	r.Delete("/{id}",bookHandler.DeleteBook)
	return r
}
