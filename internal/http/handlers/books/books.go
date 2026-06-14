package books

import (
	"net/http"

	"github.com/alokxgit/library/internal/repository"
)

type BookHandler struct{
	store repository.BookStore
}

func NewBookHandler(store repository.BookStore) *BookHandler {
	return &BookHandler{
		store: store,
	}
}

func (b *BookHandler) ListBooks(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("List Book page"))}

func (b *BookHandler) GetBook(w http.ResponseWriter, r *http.Request) {

}

func (b *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {

}

func (b *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {

}

func (b *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {

}

