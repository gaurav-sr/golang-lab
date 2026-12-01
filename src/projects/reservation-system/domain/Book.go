package domain

type Book struct {
	ID      string
	TitleId string
	Status  BookStatus
	Borrower Member
}
