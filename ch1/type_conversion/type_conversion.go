package main

import "fmt"

func main() {

	var x int = 10
	var b byte = 100
	var sum3 int = x + int(b)
	var sum4 byte = byte(x) + b 

	fmt.Println(sum3, sum4)

	var x = 10
	var x int
	var x, y int = 10, 20
	var x, y int
	var x, y = 10 , "hello"	
	var(
		x int
		y = 20
		z int = 30
		d, e = 40, "hello"
		f, g string
	)




}