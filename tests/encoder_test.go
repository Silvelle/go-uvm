package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"uvm19/src/assembler"
)

func TestEncodeOperandLimits(t *testing.T) {
	program, err := assembler.Parse("push(1048575)\nmem[8191] = pop()")
	if err != nil {
		t.Fatal(err)
	}
	got := bytes.Join(assembler.Encode(program), nil)
	want := []byte{0xC0, 0xFF, 0xFF, 0x0F, 0x6E, 0xFF, 0x1F}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X, want % X", got, want)
	}
}

func TestSpecificationBinary(t *testing.T) {
	wantBytes := []byte{0xC0, 0xB2, 0x00, 0x00, 0xFE, 0x6E, 0x4A, 0x03, 0x8E}
	const sizeLine = "Binary size: 9 bytes\n"
	const testLines = "0xC0, 0xB2, 0x00, 0x00\n0xFE\n0x6E, 0x4A, 0x03\n0x8E\n"

	for _, mode := range []struct {
		flag string
		want string
	}{
		{"-test=false", sizeLine},
		{"-test", testLines + sizeLine},
	} {
		output := filepath.Join(t.TempDir(), "spec.bin")
		command := exec.Command("go", "run", "../src", "-in", "spec.uvm", "-out", output, mode.flag)
		got, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", mode.flag, err, got)
		}
		if string(got) != mode.want {
			t.Errorf("%s: got output %q, want %q", mode.flag, got, mode.want)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, wantBytes) {
			t.Errorf("%s: got % X, want % X", mode.flag, data, wantBytes)
		}
	}
}
