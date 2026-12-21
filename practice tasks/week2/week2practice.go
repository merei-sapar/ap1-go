package main

import (
	"errors"
	"fmt"
	"strings"
)

type Member_Practice struct {
	ID    int
	Name  string
	Email string
} //first task basic

type Book struct {
	ID     int
	Title  string
	Year   int
	Author string
} //from task 4 basic

type Shelf struct {
	titles []string
} //from task 1 intermediate
func (s Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

type Catalog struct {
	books []Book
} //from task 1-3 advanced

type SliceCatalog struct {
	books []Book
}

var ErrNotFound = errors.New("book not found")

type emptyFinder struct{}

func byAuthor(books []Book) map[string][]Book {
	grouped := make(map[string][]Book)
	for _, book := range books {
		grouped[book.Author] = append(grouped[book.Author], book)
	}
	return grouped
} //task 3 intermediate

func (e emptyFinder) FindByID(id string) (Book, error) {
	return Book{}, ErrNotFound
}

// Adding book to catalog since it's giving you empty catalog
func (c *Catalog) Add(b Book) {
	c.books = append(c.books, b)
}

// renaming title by id
func (c *Catalog) Rename(id int, title string) error {
	for i := range c.books {
		if c.books[i].ID == id {
			c.books[i].Title = title
			return nil
		}
	}
	return ErrNotFound
} //it needs to change one place because it was map with constant i think(i might be wrong tho so i apologise if it's wromg)

func (c *Catalog) Search(q string) []Book {
	var results []Book
	query := strings.ToLower(q)

	for _, book := range c.books {
		if strings.Contains(strings.ToLower(book.Title), query) {
			results = append(results, book)
		}
	}

	return results
}

// removing book by id
func (c *Catalog) Remove(id int) error {
	for i := range c.books {
		if c.books[i].ID == id {
			c.books = append(c.books[:i], c.books[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("book with ID %d not found", id)
}

// finding book by id
func (c *SliceCatalog) FindByID(id int) (Book, error) {
	for _, book := range c.books {
		if book.ID == id {
			return book, nil
		}
	}
	return Book{}, errors.New("book not found")
}

func main() {
	//Practice
	//Basic: input
	m := Member_Practice{ID: 1, Name: "Nastya", Email: "nastyad@gmail.com"}
	fmt.Printf("%+v\n", Member_Practice{ID: 0, Name: "Asya", Email: "asya112@gmail.com"})
	fmt.Printf("%+v\n", m)

	//predict
	s := make([]int, 0, 3)                                      // length 0, capacity 3
	s = append(s, 1, 2)                                         // add two numbers: len 2, cap 3
	t := append(s, 3)                                           // fits into the capacity: same array
	u := append(t, 4)                                           // no room left: Go allocates a bigger array
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u)) //2, 3, 3, 3, 4, 6

	//score
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	names := []string{"aigerim", "daniyar", "timur"}
	for _, name := range names {
		score, ok := scores[name]
		if !ok {
			fmt.Printf("%s: no such student\n", name)
		} else if score == 0 {
			fmt.Printf("%s: score 0 (present)\n", name)
		} else {
			fmt.Printf("%s: score %d\n", name, score)
		}
	}

	//book counted by year
	books := []Book{
		{ID: 1, Title: "The Road Ahead", Year: 1995, Author: "Bill Gates"},
		{ID: 2, Title: "Calculus", Year: 1995, Author: "James Stewart"},
		{ID: 3, Title: "Introducing Go", Year: 2016, Author: "Caleb Doxsey"},
		{ID: 4, Title: "Source Code", Year: 2025, Author: "Bill Gates"},
	} //inputs
	booksPerYear := make(map[int]int) //finding year by map int int
	for _, book := range books {
		booksPerYear[book.Year]++
	}
	// Print how many books are from year you want to find
	fmt.Println(booksPerYear[1995])

	//Intermediate: fix bug
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles)) //the main bug is that it doesn't added to shelf hence it shows zero

	//Group by author
	booksByAuthor := byAuthor(books)
	targetAuthor := "Bill Gates"
	fmt.Printf("Books by %s:\n", targetAuthor)
	for _, b := range booksByAuthor[targetAuthor] {
		fmt.Println("-", b.Title)
	}

	//Predict sharing
	nums := []int{1, 2, 3, 4} // a slice with 4 numbers
	a := nums[:2]             // first two elements; shares the array with nums
	a = append(a, 99)         // there is room: 99 overwrites nums[2]
	fmt.Println(nums)         //1, 2, 99, 4
	//Your own finder

	//Advanced: Rename
	cat := Catalog{}
	cat.Add(Book{ID: 1, Title: "The Road Ahead", Year: 1995, Author: "Bill Gates"})
	cat.Add(Book{ID: 2, Title: "Calculus", Year: 1995, Author: "James Stewart"})
	cat.Add(Book{ID: 3, Title: "Introducing Go", Year: 2016, Author: "Caleb Doxsey"})
	cat.Add(Book{ID: 4, Title: "Source Code", Year: 2025, Author: "Bill Gates"})

	fmt.Println(cat.Rename(1, "How to Survive During Covid"))
	fmt.Println(cat.Rename(6, "Steam"))

	//Search

	fmt.Println(cat.Search("Code"))

	//Remove

	fmt.Println(cat.Remove(2))
	fmt.Println(cat.Remove(5))

	//A second implementation

	catalog := SliceCatalog{}
	book, err := catalog.FindByID(101)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Found:", book)

}
