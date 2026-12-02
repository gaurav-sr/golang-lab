package domain

type BookStatus string

const (
	BookStatusAvailable   BookStatus = "Available"
	CheckedOut  BookStatus = "CheckedOut"
)