package assembler

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type syntaxRule struct {
	pattern     *regexp.Regexp
	opcode      byte
	operandBits int
}

var rules = []syntaxRule{
	{regexp.MustCompile(`^push\s*\(\s*([0-9]+)\s*\)$`), pushConstant, constantBits},
	{regexp.MustCompile(`^push\s*\(\s*mem\s*\[\s*pop\s*\(\s*\)\s*\]\s*\)$`), readMemory, 0},
	{regexp.MustCompile(`^mem\s*\[\s*([0-9]+)\s*\]\s*=\s*pop\s*\(\s*\)$`), writeMemory, addressBits},
	{
		regexp.MustCompile(
			`^mem\s*\[\s*pop\s*\(\s*\)\s*\]\s*=\s*bitreverse\s*\(\s*mem\s*\[\s*pop\s*\(\s*\)\s*\]\s*\)$`,
		),
		reverseMemory,
		0,
	},
}

// Parse translates source lines into instructions in their original order.
func Parse(source string) ([]Instruction, error) {
	var program []Instruction
	for index, line := range strings.Split(source, "\n") {
		text, _, _ := strings.Cut(line, "#")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}

		instruction, err := parseLine(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", index+1, err)
		}
		program = append(program, instruction)
	}
	return program, nil
}

// parseLine finds a matching instruction and checks that its operand fits.
func parseLine(text string) (Instruction, error) {
	for _, rule := range rules {
		match := rule.pattern.FindStringSubmatch(text)
		if match == nil {
			continue
		}
		instruction := Instruction{A: rule.opcode}
		if rule.operandBits == 0 {
			return instruction, nil
		}
		operand, err := strconv.ParseUint(match[1], 10, rule.operandBits)
		if err != nil {
			return Instruction{}, fmt.Errorf("operand %q does not fit in %d bits", match[1], rule.operandBits)
		}
		instruction.B = uint32(operand)
		return instruction, nil
	}
	return Instruction{}, fmt.Errorf("unknown instruction: %q", text)
}
