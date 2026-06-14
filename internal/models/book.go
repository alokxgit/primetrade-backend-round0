package models

import (
	"time"

	"github.com/google/uuid"
)

type (
	AuthorRole    string
	BookCondition string
	BookStatus    string
)

const (
	RoleAuthor     AuthorRole = "author"
	RoleCoAuthor   AuthorRole = "co-author"
	RoleEditor     AuthorRole = "editor"
	RoleTranslator AuthorRole = "translator"

	ConditionGood    BookCondition = "good"
	ConditionFair    BookCondition = "fair"
	ConditionDamaged BookCondition = "damaged"
	ConditionLost    BookCondition = "lost"

	StatusAvailable   BookStatus = "available"
	StatusBorrowed    BookStatus = "borrowed"
	StatusReserved    BookStatus = "reserved"
	StatusMaintenance BookStatus = "maintenance"
)

type BookAuthor struct {
	ID   uuid.UUID  `json:"id"   db:"id"`
	Name string     `json:"name" db:"name"`
	Role AuthorRole `json:"role" db:"role"`
}

type Publisher struct {
	ID       uuid.UUID `json:"id"       db:"id"`
	Name     string    `json:"name"     db:"name"`
	Location *string   `json:"location" db:"location"`
}

type BookCopy struct {
	ID            uuid.UUID     `json:"id"             db:"id"`
	Barcode       string        `json:"barcode"        db:"barcode"`
	Condition     BookCondition `json:"condition"      db:"condition"`
	Status        BookStatus    `json:"status"         db:"status"`
	ShelfLocation string        `json:"shelf_location" db:"shelf_location"`
	AcquiredAt    time.Time     `json:"acquired_at"    db:"acquired_at"`
}

type BookMetadata struct {
	DeweyDecimal    string `json:"dewey_decimal"    db:"dewey_decimal"`
	CallNumber      string `json:"call_number"      db:"call_number"`
	TotalCopies     int    `json:"total_copies"     db:"total_copies"`
	AvailableCopies int    `json:"available_copies" db:"available_copies"`
}

type Book struct {
	ID          uuid.UUID    `json:"id"           db:"id"`
	ISBN        string       `json:"isbn"         db:"isbn"`
	ISBN13      string       `json:"isbn13"       db:"isbn13"`
	Title       string       `json:"title"        db:"title"`
	Subtitle    *string      `json:"subtitle"     db:"subtitle"`
	Slug        string       `json:"slug"         db:"slug"`
	Authors     []BookAuthor `json:"authors"      db:"-"`
	Publisher   Publisher    `json:"publisher"    db:"-"`
	Edition     string       `json:"edition"      db:"edition"`
	Language    string       `json:"language"     db:"language"`
	PublishedAt time.Time    `json:"published_at" db:"published_at"`
	Pages       int          `json:"pages"        db:"pages"`
	Genres      []string     `json:"genres"       db:"-"`
	Tags        []string     `json:"tags"         db:"-"`
	Description string       `json:"description"  db:"description"`
	CoverURL    *string      `json:"cover_image_url" db:"cover_image_url"`
	Copies      []BookCopy   `json:"copies"       db:"-"`
	Metadata    BookMetadata `json:"metadata"     db:"-"`
	CreatedAt   time.Time    `json:"created_at"   db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"   db:"updated_at"`
}

