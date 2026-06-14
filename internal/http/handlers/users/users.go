package users

import (
	"net/http"

	"github.com/alokxgit/library/internal/repository"
)

type UserHandler struct {
	store repository.UserStore
}

func NewUserHandler(store repository.BookStore) *UserHandler {
	return &UserHandler{
		store: store,
	}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("user page"))

}

func (h *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request) {

}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {

}
