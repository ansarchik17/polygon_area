package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(AreaOfPolygonInsideCircle(3, 3))
}

const PI = 3.141592653589793

func AreaOfPolygonInsideCircle(circleRadius float64, numberOfSides int) float64 {
	area := 0.5 * float64(numberOfSides) * math.Pow(circleRadius, 2) * math.Sin(2*math.Pi/float64(numberOfSides))
	roundedArea := math.Round(area*1000) / 1000
	return roundedArea
}
