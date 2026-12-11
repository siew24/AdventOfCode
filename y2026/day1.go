package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"slices"
)

func day1(partTwo bool) {
	f, err := os.Open(path.Join(PATH, "day1.txt"))
	if err != nil {
		panic(err)
	}
	defer f.Close()

	cache := map[int]int{}

	for {
		var a int
		_, err = fmt.Fscanf(f, "%d", &a)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			panic(err)
		}

		cache[a] += 1
	}

	keys := slices.SortedFunc(maps.Keys(cache), func(a, b int) int {
		return cmp.Compare(cache[a], cache[b])
	})

	result := 0
	if !partTwo {
		result = keys[len(keys)-3] * keys[len(keys)-2] * keys[len(keys)-1]
	} else {
		result = keys[0] * keys[1] * keys[2]
	}

	fmt.Println(result)
}
