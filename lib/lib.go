package lib

import (
	"sync"
)

type Lib struct {
	lib map[string]Book
	mtx sync.RWMutex
}

func NewLib() *Lib {
	return &Lib{
		lib: make(map[string]Book),
	}
}

func (l *Lib) AddBook(book Book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.lib[book.Name]; ok {
		return ErrBookAlreadyAdd
	}

	l.lib[book.Name] = book

	return nil
}

func (l *Lib) Get(name string) (Book, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	book, ok := l.lib[name]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	return book, nil
}

func (l *Lib) Read(name string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.lib[name]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	book.Read()
	l.lib[name] = book

	return book, nil

}

func (l *Lib) AllBook() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	tmp := make(map[string]Book, len(l.lib))

	for name, book := range l.lib {
		tmp[name] = book
	}

	return tmp
}

func (l *Lib) AllAuthorBook(author string) map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	tmp := make(map[string]Book)

	for name, book := range l.lib {
		if book.Author == author {
			tmp[name] = book
		}
	}

	return tmp
}

func (l *Lib) AllUnreadBook() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	tmp := make(map[string]Book)

	for name, book := range l.lib {
		if !book.IsRead {
			tmp[name] = book
		}
	}

	return tmp
}

func (l *Lib) DeleteBook(name string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.lib[name]; !ok {
		return ErrBookNotFound
	}

	delete(l.lib, name)

	return nil
}
