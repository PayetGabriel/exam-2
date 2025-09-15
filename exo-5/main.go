package main

import "fmt"

func main() {
	fmt.Println(IsSorted(f, []int{1, 2, 3, 4})) // true (croissant)
	fmt.Println(IsSorted(f, []int{4, 3, 2, 1})) // true (décroissant)
	fmt.Println(IsSorted(f, []int{1, 3, 2}))    // false (pas trié)
	fmt.Println(IsSorted(f, []int{5, 5, 5}))    // true (tous égaux)
	fmt.Println(IsSorted(f, []int{}))           // true (vide)
}

func f(a, b int) int {
	return a - b
}

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}

	ascending := true
	descending := true

	for i := 1; i < len(a); i++ {
		cmp := f(a[i-1], a[i]) // compare deux valeurs
		if cmp > 0 {
			ascending = false
		} else if cmp < 0 {
			descending = false
		}
	}

	return ascending || descending
}
