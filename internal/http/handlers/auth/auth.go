package auth

import (
	"net/http"

	"github.com/alokxgit/library/internal/repository"
)

type AuthHandler struct {
	store repository.UserStore
}

func NewAuthHandler(store repository.UserStore) *AuthHandler {
	return &AuthHandler{
		store:store,
	}
}

func (store *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("register page"))

}

func (store *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("login page"))

}

func (store *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("logout"))
}
