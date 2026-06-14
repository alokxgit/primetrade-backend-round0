package postgresql

import "github.com/jackc/pgx"

type BookRepo struct {
	db *pgx.Conn
}

func NewBookRepo(db *pgx.Conn) *BookRepo {
	return &BookRepo{
		db : db,
	}
}

func (db *BookRepo) FindAll() {

}
func (db *BookRepo) FindById() {

}
func (db *BookRepo) Create() {

}
func (db *BookRepo) Update() {

}
func (db *BookRepo) Delete() {

}
