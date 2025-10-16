package main

import (
	"os"

	"github.com/gappylul/coglang/src/lexer"
)

func main() {
	bytes, _ := os.ReadFile("./examples/01.cg")
	tokens := lexer.Tokenize(string(bytes))

	for _, token := range tokens {
		token.Debug()
	}
}