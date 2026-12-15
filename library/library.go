package library

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books in a map keyed by book ID.
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) HasBook(id string) bool {
	_, ok := l.books[id]
	return ok
}
