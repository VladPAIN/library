package http

import (
	"encoding/json"
	"errors"
	"time"
)

type BookDTO struct {
	Name   string `json:"name"`
	Author string `json:"author"`
	Pages  int    `json:"pages"`
}

func (b *BookDTO) IsValid() error {
	if b.Name == "" {
		return errors.New("name is empty")
	}

	if b.Author == "" {
		return errors.New("author is empty")
	}

	if b.Pages == 0 {
		return errors.New("pages can't be 0")
	}

	return nil

}

type ReadDTO struct {
	IsRead bool
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (e *ErrorDTO) ToString() string {
	str, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(str)
}
