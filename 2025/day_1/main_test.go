package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCrack(t *testing.T) {
	cipher := []string{
		"L68",
		"L30",
		"R48",
		"L5",
		"R60",
		"L55",
		"L1",
		"L99",
		"R14",
		"L82",
	}

	cipherBuf := bytes.NewBuffer([]byte(strings.Join(cipher, "\n")))
	want := 3
	got := Crack(cipherBuf)

	if got != want {
		t.Errorf("invalid password expected: %d, got: %d", want, got)
	}
}
