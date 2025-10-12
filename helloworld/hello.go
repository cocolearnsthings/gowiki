package main

import (
	"fmt"
	"math/rand"

	"rsc.io/quote"
)

func GreetingBank() string {
	greetings := []string{
		"Hello, World!",
		"Hi there!",
		"Greetings!",
		"Salutations!",
		"Howdy!",
	}
	return greetings[rand.Intn(len(greetings))]
}

func GetGreeting(useHello bool) string {
	if useHello {
		return GreetingBank()
	}
	return quote.Go()
}

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

var i, j int

const ConstantValue = 42

type Vertex struct {
	X int
	Y int
}

func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

func fibonacci() func() int {
	before := 0
	current := 1
	var next int
	return func() int {
		next = before + current
		before, current = current, next
		return next
	}
}

func main() {
	greeting := GetGreeting(true)
	fmt.Printf("Hello, here's the greeting for you: %s\n", greeting)

	fmt.Println("This is a print of directy returned values: ")
	fmt.Println(split(20))
	fmt.Println("This is a print of returned values that were locally assigned with := ")
	a, b := split(20)
	fmt.Println(a, b)
	fmt.Println("This is a print of returned values that were initiated with var with no value: ")
	fmt.Println(i, j)
	fmt.Println("This is a print of a constant value: ")
	fmt.Println(ConstantValue)
	// Uncommenting the next line will cause a compilation error
	// ConstantValue = 100
	fmt.Println(ConstantValue)

	fmt.Println("This is a print of an array with fixed size 4, with the 3rd element assigned to 100: ")
	var intSlice [4]int
	intSlice[2] = 100
	fmt.Println(intSlice)

	fmt.Println("This is a struct example: ")
	v := Vertex{1, 2}
	v.X = 4
	fmt.Printf("This is the struct %v and this is its pointer %p\n", v, &v)

	fmt.Println("In this section we will examine function and closers")
	pos, neg := adder(), adder()
	for i := 0; i < 10; i++ {
		fmt.Println(
			pos(i),
			neg(-2*i),
		)
	}

	fmt.Println("Here is a fibonnaci sequence")
	fib := fibonacci()
	for ; i < 10; i++ {
		fmt.Printf("%d ", fib())
	}
}
