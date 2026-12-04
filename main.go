package main

import (
	"log"

	"derekgarnett.com/aoc/2026/fulminatingFarmland"
)

func init() {
}

func main() {
	fulminatingFarmland.RearrangeInput()
	log.Println(fulminatingFarmland.GetDistance())
}
