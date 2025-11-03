package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b int) int {
	return (a * b) / gcd(a, b)
}

func main() {
	var a, b int
	fmt.Println("Enter two numbers: ")
	fmt.Scan(&a, &b)

	result := lcm(a, b)
	fmt.Printf("The LCM of %d and %d is %d\n", a, b, result)

	result = gcd(a, b)
	fmt.Printf("The GCD of %d and %d is %d\n", a, b, result)
}
