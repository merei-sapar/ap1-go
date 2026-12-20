package main

import "fmt"

type Member_Practice struct {
	ID    int
	Name  string
	Email string
}

type Shelf struct{ titles []string }

func (s Shelf) Add(t string) { s.titles = append(s.titles, t) }

func main() {
	//Practice
	//Basic: input
	m := Member_Practice{ID: 1, Name: "Nastya", Email: "nastyad@gmail.com"}
	fmt.Printf("%+v\n", Member_Practice{ID: 0, Name: "Asya", Email: "asya112@gmail.com"})
	fmt.Printf("%+v\n", m)
	//predict
	s := make([]int, 0, 3)                                      //starts from 0 to 2
	s = append(s, 1, 2)                                         //adding s, 1, and 2
	t := append(s, 3)                                           // adding new s, 3
	u := append(t, 4)                                           // adding t, 4
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u)) // will get length and capacity of s, t, and u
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
	//Intermediate: fix bug
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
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
	fmt.Println(output())
}
