package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
)

func day2(partTwo bool) {
	f, err := os.Open(path.Join(PATH, "day2.txt"))
	if err != nil {
		panic(err)
	}
	defer f.Close()

	cache := map[rune]int{
		[]rune("r")[0]: 0,
		[]rune("o")[0]: 1,
		[]rune("y")[0]: 2,
		[]rune("g")[0]: 3,
		[]rune("b")[0]: 4,
		[]rune("v")[0]: 5,
	}

	current := 0
	steps := 0
	for {
		var instruction byte
		_, err = fmt.Fscanf(f, "%c", &instruction)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			panic(err)
		}

		fmt.Printf("Current: %c\t", instruction)

		if current == cache[rune(instruction)] {
			steps += 6
			fmt.Printf("Current steps: %d\n", steps)
			continue
		}

		if cache[rune(instruction)] < current {
			current -= 6
		}

		steps += cache[rune(instruction)] - current
		current = cache[rune(instruction)]
		fmt.Printf("Current steps: %d\n", steps)
	}

	fmt.Println(steps)
}
