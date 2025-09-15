package main

import "fmt"

func main() {
	fmt.Println(ConvertAndJoin("Bonjour", 2, "Salut", 3.2))
}

func ConvertAndJoin(args ...interface{}) string {
	result := ""
	for i, word := range args {
		result += fmt.Sprint(word)
		if i != len(args)-1 {
			result += "\n"
		}
	}
	return result
}
