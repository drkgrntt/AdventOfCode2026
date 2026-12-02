package dustyShed

import (
	"log"
	"os"
	"sort"
	"strings"
)

var inputFile = "dustyShed/input.txt"
var input = []string{
	// "57",
	// "57",
	// "55",
	// "57",
	// "76",
	// "78",
	// "57",
	// "45",
	// "43",
	// "78",
	// "43",
	// "76",
	// "43",
	// "78",
	// "57",
	// "45",
	// "57",
	// "76",
	// "43",
	// "43",
	// "76",
}

func getInput() []string {
	if len(input) > 0 {
		return input
	}

	os.ReadFile(inputFile)
	bytes, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	content := string(bytes)
	for _, line := range strings.Split(content, "\n") {
		if line != "" {
			input = append(input, line)
		}
	}

	return input
}

func GetIds(least bool) []string {
	mapping := map[string]int{}
	for _, id := range getInput() {
		if _, ok := mapping[id]; !ok {
			mapping[id] = 0
		}
		mapping[id]++
	}

	qtys := []int{}
	for _, qty := range mapping {
		qtys = append(qtys, qty)
	}
	sort.Slice(qtys, func(i, j int) bool {
		return qtys[i] > qtys[j]
	})

	qtyRange := []int{0, 1, 2}
	if least {
		qtysLen := len(qtys)
		qtyRange = []int{qtysLen - 1, qtysLen - 2, qtysLen - 3}
	}

	ids := []string{}
	for id, qty := range mapping {
		isId := false
		for _, selectedQty := range qtyRange {
			if qty == qtys[selectedQty] {
				isId = true
			}
		}
		if isId {
			ids = append(ids, id)
		}
	}

	return ids
}
