package main

import (
	"log"
	"strings"
)

func main() {
	priceStr := "0.02"
	priceParts := strings.Split(priceStr, ".")
	log.Println(priceParts)
}
