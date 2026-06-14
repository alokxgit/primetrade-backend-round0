package postgresql

import (
	"github.com/jackc/pgx"
)

type UserRepo struct {
	db *pgx.Conn
}

func NewUserRepo(db *pgx.Conn) *UserRepo {
	return &UserRepo{
		db : db,
	}
}

func (db *UserRepo) FindAll() {

}
func (db *UserRepo) FindById() {

}
func (db *UserRepo) Create() {

}
func (db *UserRepo) Update() {

}
func (db *UserRepo) Delete() {

}
