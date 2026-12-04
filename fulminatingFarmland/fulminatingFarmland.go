package fulminatingFarmland

import (
	"log"
	"os"
	"sort"
	"strings"
)

var inputFile = "fulminatingFarmland/input.txt"

// var input = "obbvb"

// var input = "roygbv"

// var input = "vbgyor"

// var input = "vvvvvv"

// var input = "rybryb"

// var input = "vrvbvg"

// var input = "groovyyoyo"

// var input = "roygbvroygbvroygbv"

var input = ""

func getInput() []string {
	if len(input) == 0 {
		os.ReadFile(inputFile)
		bytes, err := os.ReadFile(inputFile)
		if err != nil {
			log.Fatal(err)
		}

		input = string(bytes)
	}

	return strings.Split(input, "")
}

var mapping = map[string]int{
	"r": 1,
	"o": 2,
	"y": 3,
	"g": 4,
	"b": 5,
	"v": 6,
}

var currentPoint = "r"

func getDistanceBetweenPoints(point string, nextPoint string) int {
	thisVal := mapping[point]
	nextVal := mapping[nextPoint]

	// log.Println(point, thisVal, nextPoint, nextVal)

	if thisVal >= nextVal {
		nextVal = nextVal + 6
	}

	// log.Println(nextVal - thisVal)

	return nextVal - thisVal
}

func GetDistance() (distance int) {
	for _, point := range getInput() {
		if strings.TrimSpace(point) == "" {
			continue
		}
		if currentPoint == "" {
			currentPoint = point
			continue
		}
		distance += getDistanceBetweenPoints(currentPoint, point)
		currentPoint = point
	}

	return
}

var colorOrder = []string{"r", "o", "y", "g", "b", "v"}

func RearrangeInput() {
	inputMapping := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}
	for _, point := range getInput() {
		inputMapping[point]++
	}

	applicablePoints := []string{}
	optimalFromRed := []string{}
	for _, point := range colorOrder {
		qty := inputMapping[point]
		if qty > 0 {
			applicablePoints = append(applicablePoints, point)
			optimalFromRed = append(optimalFromRed, point)
		}
	}

	// log.Println("input", input)
	// log.Println("inputMapping", inputMapping)
	// log.Println("applicablePoints", applicablePoints)

	sort.Slice(optimalFromRed, func(i, j int) bool {
		da := getDistanceBetweenPoints(currentPoint, optimalFromRed[j])
		db := getDistanceBetweenPoints(currentPoint, optimalFromRed[i])
		return da < db
	})

	optimalStart := optimalFromRed[0]
	// log.Println("optimalStart", optimalStart)

	sort.Slice(applicablePoints, func(i, j int) bool {
		pointI := applicablePoints[i]
		pointJ := applicablePoints[j]

		di := getDistanceBetweenPoints(optimalStart, pointI)
		dj := getDistanceBetweenPoints(optimalStart, pointJ)

		// log.Println("pointI", pointI, "pointJ", pointJ)
		// log.Println("di", di, "dj", dj)

		return di > dj
	})

	input = ""
	for _, point := range applicablePoints {
		qty := inputMapping[point]
		for range qty {
			input += point
		}
	}
	// log.Println("input", input)
}
