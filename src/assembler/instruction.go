// Package assembler translates the variant 19 assembly language.
package assembler

import "fmt"

const (
	pushConstant  = 192
	readMemory    = 254
	writeMemory   = 110
	reverseMemory = 142

	constantBits = 20
	addressBits  = 13
)

// Instruction holds the opcode A and, when present, the operand B.
// B is zero for instructions without an encoded operand.
type Instruction struct {
	A byte
	B uint32
}

// String formats the fields shown in the specification's examples.
func (instruction Instruction) String() string {
	switch instruction.A {
	case pushConstant, writeMemory:
		return fmt.Sprintf("A=%d, B=%d", instruction.A, instruction.B)
	default:
		return fmt.Sprintf("A=%d", instruction.A)
	}
}
