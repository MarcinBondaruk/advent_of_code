package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

type Cracker struct {
	ringSize int
	counter  int
	position int
}

func (c *Cracker) Counter() int {
	return c.counter
}

func (c *Cracker) Rotate(direction byte, value int) error {
	switch direction {
	case 'L':
		fmt.Println("rotating left", value)
		c.position = (c.position - value) % c.ringSize
	case 'R':
		fmt.Println("rotating right", value)
		c.position = (c.position + value) % c.ringSize
	default:
		return fmt.Errorf("invalid direction")
	}

	fmt.Println("position after rotation", c.position)

	if c.position == 0 {
		c.counter++
	}

	return nil
}

func Crack(cipher io.Reader) int {
	cracker := &Cracker{position: 50, ringSize: 100}
	chunk := make([]byte, 8)
	line := ""
	for {

		n, err := cipher.Read(chunk)
		chunk = chunk[:n]

		for k := range chunk {
			if chunk[k] == '\n' {
				value, _ := strconv.Atoi(line[1:])
				cracker.Rotate(line[0], value)
				line = ""
				continue
			}

			line += string(chunk[k])
		}

		if err == io.EOF {
			return cracker.Counter()
		}
	}
}

func main() {
	file, err := os.Open("./cipher")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	fmt.Println(Crack(file))

}
