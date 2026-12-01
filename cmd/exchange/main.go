package main

import (
	"bytes"
	"fmt"
	"log"
)

func main() {
	symbol, _ := StockShareStrToSymbol("NVDI")
	log.Println(symbol)
	log.Println(SymbolToStockShareStr(symbol))
}

type (
	Symbol [8]byte
)

func StockShareStrToSymbol(name string) (Symbol, error) {
	symbol := Symbol{}

	if len(name) == 0 || len(name) > len(symbol) {
		return symbol, fmt.Errorf("empty_stock_share_name")
	}

	for i := range len(name) {
		symbol[i] = name[i]
	}

	return symbol, nil
}

func SymbolToStockShareStr(symbol Symbol) string {
	n := bytes.IndexByte(symbol[:], 0)
	// if n = -1 it means no zeros and the symbol is all filled = [A A P L X A D L] so we copy all of the symbol inside the string
	if n == -1 {
		n = len(symbol)
	}
	return string(symbol[:n])
}
