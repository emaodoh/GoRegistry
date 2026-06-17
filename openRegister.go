package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func openRegister() (map[string]int, error) {
	input, err := os.Open("list.txt")

	if err != nil {
		return nil, fmt.Errorf("err : %s", err)
	}

	defer input.Close()

	scanner := bufio.NewScanner(input)
	userRegistry := make(map[string]int)

	for scanner.Scan() {
		text := scanner.Text()

		word := strings.Split(text, ",")
		if len(word) == 2 {
			userName := strings.TrimSpace(word[0])
			age, err := strconv.Atoi(strings.TrimSpace(word[1]))
			if err != nil {
				fmt.Println(err)
				continue
			}
			userRegistry[userName] = age
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err

	}
	return userRegistry, nil
}
