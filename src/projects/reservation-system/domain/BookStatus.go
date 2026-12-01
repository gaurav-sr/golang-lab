package domain

type BookStatus string

const (
	BookStatusAvailable   BookStatus = "Available"
	BookStatusCheckedOut  BookStatus = "CheckedOut"
)