package main

import "fmt"

func main() {
	var userName string = "Bhavesh"
	fmt.Println(userName)
	fmt.Printf("Variable is of type : %T \n", userName)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type : %T \n", isLoggedIn)

	var smallFloat float32 = 100.12345678901234567890
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type : %T \n", smallFloat)

	var bigFloat float64 = 100.12345678901234567890
	fmt.Println(bigFloat)
	fmt.Printf("Variable is of type : %T \n", bigFloat)

	var myString = "this is a sample string"
	fmt.Println(myString)
	fmt.Printf("Variable is of type : %T \n", myString)

	myString2 := 100.123
	fmt.Println(myString2)
	fmt.Printf("Variable is of type : %T \n", myString2)
}
