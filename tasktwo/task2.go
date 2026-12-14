package main

import (
	"errors"
	"fmt"
	"strings"
)

const MinYear, MaxYear = 1450, 2026

type Publisher struct {
	Name string
	City string
}

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Pages     int
	Publisher Publisher
	Available bool
}

func NewBook(id int, title, author string, year, pages int, pub Publisher) (Book, error) {
	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)

	if id <= 0 {
		return Book{}, fmt.Errorf("id must be positive, got %d", id)
	}
	if title == "" {
		return Book{}, errors.New("title must not be empty")
	}
	if author == "" {
		return Book{}, errors.New("author must not be empty")
	}
	if year < MinYear || year > MaxYear {
		return Book{}, fmt.Errorf("year %d out of range %d-%d", year, MinYear, MaxYear)
	}
	if pages <= 0 {
		return Book{}, fmt.Errorf("pages must be positive, got %d", pages)
	}

	return Book{
		ID:        id,
		Title:     title,
		Author:    author,
		Year:      year,
		Pages:     pages,
		Publisher: pub,
		Available: true,
	}, nil
}

func Borrow(b *Book) error {
	if b.Available == false {
		return fmt.Errorf("book %d (%q) is already borrowed", b.ID, b.Title)
	}
	b.Available = false
	return nil
}

func Return(b *Book) error {
	if b.Available == true {
		return fmt.Errorf("book %d (%q) is not borrowed", b.ID, b.Title)
	}
	b.Available = true
	return nil
}

func Describe(b Book) string {
	status := "available"
	if b.Available == false {
		status = "borrowed"
	}
	return fmt.Sprintf("#%d %s by %s (%d, %s, %s), %d pages, %s",
		b.ID, b.Title, b.Author, b.Year, b.Publisher.Name, b.Publisher.City, b.Pages, status)
}

func main() {
	pub := Publisher{Name: "Steppe Press", City: "Astana"}

	book1, err := NewBook(1, " The Gopher's Handbook ", " A. Gopher ", 2026, 352, pub)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println(Describe(book1))
	}

	_, err = NewBook(2, "   ", "Author", 2020, 100, pub)
	fmt.Println("error:", err)

	_, err = NewBook(3, "Title", "Author", 1200, 100, pub)
	fmt.Println("error:", err)

	_, err = NewBook(0, "Title", "Author", 2020, 100, pub)
	fmt.Println("error:", err)

	err = Borrow(&book1)
	fmt.Printf("borrow: %v\n", err)

	err = Borrow(&book1)
	fmt.Printf("borrow: %v\n", err)

	fmt.Println(Describe(book1))

	err = Return(&book1)
	fmt.Printf("return: %v\n", err)

	err = Return(&book1)
	fmt.Printf("return: %v\n", err)

	c := book1
	c.Title = "A Changed Copy"
	c.Publisher.City = "Almaty"

	fmt.Printf("original: %s / %s\n", book1.Title, book1.Publisher.City)
	fmt.Printf("copy:     %s / %s\n", c.Title, c.Publisher.City)

	if book1 == c {
		fmt.Println("equal after copy? true")
	} else {
		fmt.Println("equal after copy? false")
	}
}
