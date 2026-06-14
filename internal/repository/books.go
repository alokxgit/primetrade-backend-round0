package repository

import (
	"github.com/alokxgit/library/internal/storage/postgresql"
)

type BookStore interface {
	FindAll()
	FindById()
	Create()
	Update()
	Delete()
}

var _ BookStore = (*postgresql.BookRepo)(nil)
