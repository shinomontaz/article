package main

import (
	"fmt"
	"math/rand"

	"github.com/faiface/pixel"
)

func main() {
	r := rand.New(rand.NewSource(42)) // same random numbers every time for testing

	qt := New(0, pixel.R(0, 0, 1000, 1000))
	for range 30 {
		qt.Insert(pixel.V(r.Float64()*1000, r.Float64()*1000))
	}

	// how it splits
	fmt.Println(qt.Print())

	left := qt.Retrieve(pixel.R(10, 10, 400, 400))
	fmt.Println("left:", len(left), left)

	// top right corner
	right := qt.Retrieve(pixel.R(600, 600, 990, 990))
	fmt.Println("right:", len(right), right)

	fmt.Println("left again:", len(left), left)
}
