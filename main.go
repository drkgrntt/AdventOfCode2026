package main

import (
	"log"

	"derekgarnett.com/aoc/2026/dustyShed"
)

func init() {
}

func main() {
	ids := dustyShed.GetIds(true)
	log.Println(ids)
}
