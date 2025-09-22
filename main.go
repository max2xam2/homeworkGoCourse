package main

import (
	"homeworkGoCourse/book"
	"homeworkGoCourse/library"
)

func main() {
	lib := &library.Library{
		Books: make(map[string]int),
		Storage: library.Storage{
			Books: []book.Book{},
		},
	}

	books := []book.Book{
		{Title: "Three comrades", Author: "Remark", Year: 1936},
		{Title: "Сrime and punishment", Author: "Dostoevskiy", Year: 1865},
	}

	for i := range books {
		lib.AddNewBook(&books[i])
	}

	lib.PrintTitleAllBooks()

	newBook := book.Book{Title: "Collection of jokes", Author: "Nikulin", Year: 1997}

	lib.AddNewBook(&newBook)

	lib.PrintTitleAllBooks()

	lib.DeleteBook("Сrime and punishment")

	lib.PrintTitleAllBooks()

	lib.PrintInfoBook("Collection of jokes")

	lib.PrintInfoBook("Сrime and punishment")

	newBooks := []book.Book{
		{Title: "Think slowly... Decide quickly", Author: "Kaneman", Year: 2011},
		{Title: "NLP", Author: "Bakirov", Year: 2014},
	}

	for i := range newBooks {
		lib.AddNewBook(&newBooks[i])
	}

	lib.PrintTitleAllBooks()

	lib.PrintInfoBook("Think slowly... Decide quickly")

	lib.PrintInfoBook("NLP")
}
