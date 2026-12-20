package main

import "fmt"

type Member_Practice struct {
	ID    int
	Name  string
	Email string
}
type Book struct {
	Title string
	Year  int
} //from task 4 basic
type Shelf struct {
	titles []string
} //from task 1 intermediate
func (s Shelf) Add(t string) {
	s.titles = append(s.titles, t)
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
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u)) //2, 3, 2, 5, 2, 6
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
		{Title: "Book A", Year: 2021},
		{Title: "Book B", Year: 2022},
		{Title: "Book C", Year: 2022},
		{Title: "Book D", Year: 2023},
	} //inputs
	booksPerYear := make(map[int]int) //finding year by map int int
	for _, book := range books {
		booksPerYear[book.Year]++
	}
	// Print how many books are from 2022
	fmt.Println(booksPerYear[2022])
	//Intermediate: fix bug
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles)) //the main bug is that it doesn't added to shelf hence it shows zero
	//Group by author

	//Predict sharing
	nums := []int{1, 2, 3, 4} // a slice with 4 numbers
	a := nums[:2]             // first two elements; shares the array with nums
	a = append(a, 99)         // there is room: 99 overwrites nums[2]
	fmt.Println(nums)         //1, 2, 99, 4
	//Your own finder

	//Advanced: Rename

	//Search

	//Remove

	//A second implementation
	//Assignment
}
