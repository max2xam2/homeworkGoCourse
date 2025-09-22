package library

import "homeworkGoCourse/book"

type Storage struct {
	Books []book.Book
	getID func() int
}

func (s *Storage) AddBook(books *book.Book) {
	s.Books = append(s.Books, *books)
}

func (s *Storage) GetBookById(id int) *book.Book {
	for i := range s.Books {
		if s.Books[i].GetId() == id {
			return &s.Books[i]
		}
	}
	return nil
}
