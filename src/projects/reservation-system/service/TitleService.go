package service

import(
	"projects/reservation-system/domain"
)

type TitleService struct{}

func (ts TitleService) BorrowBook(book domain.Book, borrower domain.Member) (domain.Book, error) {
	book.Status = domain.CheckedOut
	book.Borrower = borrower
	return book, nil
}

func About() string {
	return "This is a title service"
}