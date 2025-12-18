package main

import (
	"bytes"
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

func (c *Cracker) click(direction byte, rotation, newPosition int) int {
	clicks := rotation / c.ringSize
	if c.position == 0 {
	} else if newPosition == 0 {
		clicks++
	} else if direction == 'L' && c.position < newPosition {
		clicks++
	} else if direction == 'R' && c.position > newPosition {
		clicks++
	}

	return clicks
}

func (c *Cracker) rotate(direction byte, rotation int) (int, error) {
	newPosition := 0
	switch direction {
	case 'L':
		newPosition = (c.ringSize + (c.position-rotation)%c.ringSize) % c.ringSize
	case 'R':
		newPosition = (c.position + rotation) % c.ringSize
	default:
		return 0, fmt.Errorf("unknow direction")
	}

	return newPosition, nil
}

func (c *Cracker) Crack(cipher io.Reader) error {
	buffer := make([]byte, 4096)
	var leftovers []byte

	for {
		n, err := cipher.Read(buffer)

		if n > 0 {
			data := append(leftovers, buffer[:n]...)

			for {
				idx := bytes.IndexByte(data, '\n')
				if idx == -1 {
					leftovers = make([]byte, len(data))
					copy(leftovers, data)
					break
				}

				line := data[:idx]
				if err := c.ProcessByteLine(line); err != nil {
					return err
				}
				data = data[idx+1:]
			}
		}

		if err == io.EOF {
			if len(leftovers) > 0 {
				return c.ProcessByteLine(leftovers)
			}

			return nil
		}

		if err != nil {
			return nil
		}
	}
}

func (c *Cracker) ProcessByteLine(line []byte) error {
	// line is CMD [L,R] and Rotation
	rotation, _ := strconv.Atoi(string(line[1:]))
	newPosition, _ := c.rotate(line[0], rotation)
	clicks := c.click(line[0], rotation, newPosition)

	c.position = newPosition
	c.counter += clicks

	return nil
}

func main() {
	file, err := os.Open("./cipher")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	cracker := &Cracker{position: 50, ringSize: 100}
	err = cracker.Crack(file)
	fmt.Println(cracker.Counter())
}
