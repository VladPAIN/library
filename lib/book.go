package lib

import "time"

type Book struct {
	Name     string     `json:"name"`
	Author   string     `json:"author"`
	Pages    int        `json:"pages"`
	IsRead   bool       `json:"read"`
	TimeAdd  time.Time  `json:"timeadd"`
	TimeRead *time.Time `json:"timeread"`
}

func NewBook(name string, author string, pages int) Book {
	return Book{
		Name:     name,
		Author:   author,
		Pages:    pages,
		IsRead:   false,
		TimeAdd:  time.Now(),
		TimeRead: nil,
	}
}

func (b *Book) Read() {
	readTime := time.Now()

	b.IsRead = true
	b.TimeRead = &readTime
}
