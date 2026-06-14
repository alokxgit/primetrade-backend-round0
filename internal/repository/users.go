package repository

import (
	"github.com/alokxgit/library/internal/storage/postgresql"
)

type UserStore interface {
	FindAll()
	FindById()
	Create()
	Update()
	Delete()
}

var _ UserStore = (*postgresql.UserRepo)(nil)
