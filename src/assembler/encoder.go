package assembler

import "encoding/binary"

const (
	opcodeBits      = 8
	opcodeOnlySize  = 1
	writeMemorySize = 3
	pushSize        = 4
)

// Encode converts the instructions returned by Parse into one byte slice per instruction.
func Encode(program []Instruction) [][]byte {
	code := make([][]byte, 0, len(program))
	for _, instruction := range program {
		code = append(code, encodeInstruction(instruction))
	}
	return code
}

// encodeInstruction puts A in the lowest byte and B immediately above it.
func encodeInstruction(instruction Instruction) []byte {
	value := uint32(instruction.A) | instruction.B<<opcodeBits
	var buffer [pushSize]byte
	binary.LittleEndian.PutUint32(buffer[:], value)

	switch instruction.A {
	case pushConstant:
		return buffer[:]
	case writeMemory:
		return buffer[:writeMemorySize]
	default:
		return buffer[:opcodeOnlySize]
	}
}
