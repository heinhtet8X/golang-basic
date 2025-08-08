package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// func createBill() Bill {
// 	reader := bufio.NewReader(os.Stdin);
// }

func main() {
	// myBill := createBill()
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Pls add something : ")

	name, _ := reader.ReadString('\n')

	fmt.Print("You add :", strings.TrimSpace(name))
}

// func main() {
// 	x := getBill("Hein")

// 	name, index := x.getName()

// 	fmt.Print(x, "\n")
// 	fmt.Print(index, name, "\n")

// 	fmt.Println("here two")

// 	{
// 		fmt.Println("here one")
// 		defer fmt.Println("Done...")
// 	}
// }
