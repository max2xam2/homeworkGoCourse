package library

import (
	"fmt"
	"hash/fnv"
	_ "hash/fnv"
	"homeworkGoCourse/book"
)

type Library struct {
	Books   map[string]int
	Storage Storage
}

func GenerationIdForBook(title, author string) int {
	hash := fnv.New32a()
	hash.Write([]byte(title))
	hash.Write([]byte(author))
	return int(hash.Sum32())
}

func (l *Library) AddNewBook(b *book.Book) {
	id := GenerationIdForBook(b.GetTitle(), b.GetAuthor())
	b.SetId(id)
	l.Storage.AddBook(b)
	l.Books[b.GetTitle()] = id
}

func (l *Library) GetBook(title string) *book.Book {
	id := l.Books[title]
	if id == 0 {
		return nil
	}
	return l.Storage.GetBookById(id)
}

func (l *Library) PrintTitleAllBooks() {
	for title := range l.Books {
		fmt.Println(title)
	}
}

func (l *Library) DeleteBook(title string) *book.Book {
	id := l.Books[title]
	if id == 0 {
		return nil
	}
	delete(l.Books, title)
	var list *book.Book
	for index, b := range l.Storage.Books {
		if b.GetId() == id {
			list = &l.Storage.Books[index]
			l.Storage.Books = append(l.Storage.Books[:index], l.Storage.Books[index+1:]...)
			break
		}
	}
	return list
}

func (l *Library) PrintInfoBook(title string) {
	b := l.GetBook(title)
	if b == nil {
		fmt.Println("Book does not exist")
		return
	}
	fmt.Println(b.GetTitle(), b.GetAuthor(), b.GetYear())
}
