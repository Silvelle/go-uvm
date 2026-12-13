package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"uvm19/src/assembler"
)

// main reads the command-line options and reports assembly errors.
func main() {
	input := flag.String("in", "", "source program path")
	output := flag.String("out", "", "binary output path (reserved until stage 2)")
	testMode := flag.Bool("test", false, "print instruction fields")
	flag.Parse()

	if err := run(*input, *output, *testMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run parses the source file and prints its fields in test mode.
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
	if testMode {
		for _, instruction := range program {
			fmt.Println(instruction)
		}
	}
	return nil
}
