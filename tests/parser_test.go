package tests

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"uvm19/src/assembler"
)

func TestSpecificationFields(t *testing.T) {
	source, err := os.ReadFile("spec.uvm")
	if err != nil {
		t.Fatal(err)
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	want := []assembler.Instruction{
		{A: 192, B: 178},
		{A: 254},
		{A: 110, B: 842},
		{A: 142},
	}
	if !reflect.DeepEqual(program, want) {
		t.Fatalf("got %v, want %v", program, want)
	}
}

func TestParseOperandLimits(t *testing.T) {
	source := "\n push ( 1048575 ) # max constant\nmem [ 8191 ] = pop ( )\n"
	program, err := assembler.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	want := []assembler.Instruction{{A: 192, B: 1048575}, {A: 110, B: 8191}}
	if !reflect.DeepEqual(program, want) {
		t.Fatalf("got %v, want %v", program, want)
	}
}

func TestParseInvalidLine(t *testing.T) {
	for _, line := range []string{"push(1048576)", "mem[8192] = pop()", "push(-1)", "push(1) extra"} {
		_, err := assembler.Parse("# comment\n" + line)
		if err == nil || !strings.Contains(err.Error(), "line 2:") {
			t.Errorf("for %q, expected an error on line 2, got %v", line, err)
		}
	}
}
