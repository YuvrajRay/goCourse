package main

import "fmt"

func main() {
	//Simple iteration over a range
	// for i := 1; i <= 5; i++ {
	// 	fmt.Println("Value of i is:", i)
	// }

	//iterate over a collection
	// numbers := []int {1,2,3,4,5,6,7,8,9,10}
	// for index, value := range numbers{
	// 	fmt.Printf("index: %d and value is: %d\n", index, value)
	// }

	// for i:=1; i<=10; i++ {
	// 	if i%2 == 0{
	// 		continue //continue the loop but skip out the next lines in current iteration
	// 	}
	// 	fmt.Println("Odd number", i)
	// 	if i == 5{
	// 		break //break oput of the loop
	// 	}

	// } 

	// rows := 5
	// //outer loop
	// for i:= 1; i<=rows; i++{
	// 	//inner loop for space before stars
	// 	for j:=1; j<=rows - i ;j++{
	// 		fmt.Print(" ")
	// 	}
	// 	//inner loop for stars
	// 	for k := 1; k<=2*i - 1; k++ {
	// 		fmt.Print("*")
	// 	}
	// 	fmt.Println() //moving to next line
	// }

	for i:= range 10{ // same as Python
		fmt.Println(10 - i)
	}
}
