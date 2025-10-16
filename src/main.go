package main

import (
	"os"

	"github.com/gappylul/coglang/src/lexer"
	"github.com/gappylul/coglang/src/parser"
	"github.com/sanity-io/litter"
)

func main() {
	bytes, _ := os.ReadFile("./examples/02.cg")
	tokens := lexer.Tokenize(string(bytes))

	ast := parser.Parse(tokens)
	litter.Dump(ast)
}