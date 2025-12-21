package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// myRune := '¿' // rune literal; defaults to type rune
	// fmt.Printf("myRune Type: %T\n", myRune)
	// fmt.Printf("myRune value: %v\n", myRune)
	// fmt.Printf("myRune Unicode Character: %c\n", myRune)
	// fmt.Printf("myRune UniCode Codepoint: %U\n", myRune)

	// myString := "❗hello"
	// for i, v := range myString {
	// 	fmt.Printf("Index: %d\tCharacter: %c\t\t Code Point: %U\n", i, v, v)
	// }

	myString := "❗hello"
	stringLength := len(myString)
	numberOfRunes := utf8.RuneCountInString(myString)

	fmt.Printf("myString - Length: %d - Runes: %d \n", stringLength, numberOfRunes)
}
