package main

import "fmt"

func main() {
	fmt.Println(CountIf(countainsA, []string{"Salut", "Avant", "Ananas", "Bonjour"}))                  // Nombre de mots qui contiennent la lettre a : 3
	fmt.Println(CountIf(countainsA, []string{"Apple", "Mac", "Windows", "Lenovo", "Android", "Acer"})) // Nombre de mots qui contiennent la lettre a : 4
}

func countainsA(s string) bool {
	for _, word := range s {
		if word == 'a' || word == 'A' {
			return true
		}
	}
	return false
}

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for _, v := range tab {
		if f(v) {
			count++
		}
	}
	return count
}
