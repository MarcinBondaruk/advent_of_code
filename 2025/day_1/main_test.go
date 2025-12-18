package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRotate(t *testing.T) {
	cracker := &Cracker{position: 50, ringSize: 100}
	commands := []struct {
		direction byte
		rotation  int
		want      int
	}{
		{'L', 51, 99},
		{'R', 51, 1},
		{'L', 50, 0},
		{'R', 50, 0},
		{'L', 60, 90},
		{'R', 60, 10},
		{'L', 100, 50},
		{'R', 100, 50},
		{'L', 200, 50},
		{'R', 200, 50},
		{'L', 250, 0},
		{'R', 250, 0},
		{'L', 300, 50},
		{'R', 300, 50},
	}

	for _, v := range commands {
		got, _ := cracker.rotate(v.direction, v.rotation)

		if got != v.want {
			t.Errorf("wrong positionfor command: %s, %v, want %d, got %d", string(v.direction), v, v.want, got)
		}
	}
}

func TestCracker(t *testing.T) {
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
	want := 6
	cracker := &Cracker{position: 50, ringSize: 100}
	err := cracker.Crack(cipherBuf)
	if err != nil {
		t.Errorf("error occured %s", err)
	}
	got := cracker.Counter()

	if got != want {
		t.Errorf("invalid password expected: %d, got: %d", want, got)
	}
}
