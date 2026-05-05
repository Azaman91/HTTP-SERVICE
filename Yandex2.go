package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	h, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	w, _ := strconv.Atoi(scanner.Text())

	matrix := make([][]byte, h)
	for i := 0; i < h; i++ {
		scanner.Scan()
		line := scanner.Text()
		parts := strings.Fields(line)

		matrix[i] = make([]byte, w)
		for j := 0; j < w && j < len(parts); j++ {
			if parts[j][0] == 'x' {
				matrix[i][j] = '-'
			} else {
				matrix[i][j] = parts[j][0]
			}
		}
	}

	matrix = solve(matrix, h, w)

	for i := 0; i < h; i++ {
		for j := 0; j < w; j++ {
			fmt.Printf("%c ", matrix[i][j])
		}
		fmt.Println()
	}
}

func solve(m [][]byte, h, w int) [][]byte {
	for j := 0; j < w; j++ {
		cnt := 0
		for i := 0; i < h; i++ {
			if m[i][j] == '0' {
				cnt++
			}
		}
		for i := h - 1; i >= 0; i-- {
			if cnt > 0 {
				m[i][j] = '0'
				cnt--
			} else {
				m[i][j] = '-'
			}
		}
	}

	for j := 0; j < w-1; j++ {
		ch := 0
		rh := 0
		for i := 0; i < h; i++ {
			if m[i][j] == '0' {
				ch++
			}
			if m[i][j+1] == '0' {
				rh++
			}
		}
		if rh > ch {
			for i := 0; i < h; i++ {
				if m[i][j+1] == '0' {
					m[i][j+1] = '-'
					for k := h - 1; k >= 0; k-- {
						if m[k][j] == '-' {
							m[k][j] = '0'
							break
						}
					}
					break
				}
			}
		}
	}
	return m
}
