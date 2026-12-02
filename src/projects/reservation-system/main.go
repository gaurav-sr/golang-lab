package main

import ("fmt"
	"projects/reservation-system/domain"
	"projects/reservation-system/service"
)
	
func main() {
	fmt.Println("Hello, Reservation System")
	
	merchantofvenice := domain.Title {
		ID:   "1",
		Name: "Merchant of Venice",
	}
	fmt.Println(merchantofvenice)

	book_1 := domain.Book {
		ID:    "1",
		TitleId: merchantofvenice.ID,
		Status: domain.BookStatusAvailable,
	}
	book_2 := domain.Book {
		ID:    "2",
		TitleId: merchantofvenice.ID,
		Status: domain.BookStatusAvailable,
	}

	merchantofvenice_books := []domain.Book{book_1, book_2}
	merchantofvenice.Books = merchantofvenice_books
	fmt.Println(merchantofvenice)

	// borrow book example
	member_1 := domain.Member {
		ID:   "1",
		Name: "John Doe",
	}
	var TitleService service.TitleService = service.TitleService{}
	book, err := TitleService.BorrowBook(book_1, member_1)
	if err != nil {
		fmt.Println("Error borrowing book:", err)
	} else {
		fmt.Println("Book borrowed successfully")
		fmt.Println(book)
	}

	// Public method declared in a service package can be 
	// called directly without creating an instance of the service
	var about = service.About()
	fmt.Println(about)
}