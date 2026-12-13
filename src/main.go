package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"uvm19/src/assembler"
)

// main reads the command-line options and reports assembly errors.
func main() {
	input := flag.String("in", "", "source program path")
	output := flag.String("out", "", "binary output path")
	testMode := flag.Bool("test", false, "print instruction bytes")
	flag.Parse()

	if err := run(*input, *output, *testMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run parses the source file, writes machine code, and reports its size.
func run(input, output string, testMode bool) error {
	if input == "" || output == "" {
		return errors.New("specify both -in and -out; see -h for help")
	}
	source, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		return err
	}
	code := assembler.Encode(program)
	binaryCode := bytes.Join(code, nil)
	if err := os.WriteFile(output, binaryCode, 0o644); err != nil {
		return err
	}
	if testMode {
		printBytes(code)
	}
	fmt.Printf("Binary size: %d bytes\n", len(binaryCode))
	return nil
}

// printBytes displays each encoded instruction on its own line.
func printBytes(code [][]byte) {
	for _, instruction := range code {
		var parts []string
		for _, value := range instruction {
			parts = append(parts, fmt.Sprintf("0x%02X", value))
		}
		fmt.Println(strings.Join(parts, ", "))
	}
}
