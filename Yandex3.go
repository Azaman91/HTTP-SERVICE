package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Subset struct {
	mask int
	sum  int64
	size int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Читаем 40 чисел
	nums := make([]int64, 40)
	idx := 0
	for scanner.Scan() && idx < 40 {
		line := scanner.Text()
		parts := strings.Fields(line)
		for _, p := range parts {
			if idx >= 40 {
				break
			}
			nums[idx], _ = strconv.ParseInt(p, 10, 64)
			idx++
		}
	}

	// Meet-in-the-Middle: делим на две половины по 20
	half := 20
	leftNums := nums[:half]
	rightNums := nums[half:]

	// Генерируем все непустые подмножества левой половины
	leftSubsets := make([]Subset, 0, 1<<half)
	for mask := 1; mask < (1 << half); mask++ {
		var sum int64
		size := 0
		for i := 0; i < half; i++ {
			if mask&(1<<i) != 0 {
				sum += leftNums[i]
				size++
			}
		}
		leftSubsets = append(leftSubsets, Subset{mask: mask, sum: sum, size: size})
	}

	// Сортируем левые подмножества по сумме
	sort.Slice(leftSubsets, func(i, j int) bool {
		if leftSubsets[i].sum == leftSubsets[j].sum {
			return leftSubsets[i].size < leftSubsets[j].size
		}
		return leftSubsets[i].sum < leftSubsets[j].sum
	})

	// Для каждого правого подмножества ищем левое с такой же суммой
	for mask := 1; mask < (1 << half); mask++ {
		var sum int64
		size := 0
		for i := 0; i < half; i++ {
			if mask&(1<<i) != 0 {
				sum += rightNums[i]
				size++
			}
		}

		// Бинарный поиск по левым подмножествам
		leftIdx := sort.Search(len(leftSubsets), func(i int) bool {
			return leftSubsets[i].sum >= sum
		})

		// Проверяем все левые подмножества с такой же суммой
		for leftIdx < len(leftSubsets) && leftSubsets[leftIdx].sum == sum {
			left := leftSubsets[leftIdx]

			// Проверяем, что подмножества не пересекаются
			// (они из разных половин, поэтому всегда не пересекаются)
			// Собираем индексы левого подмножества (1-based)
			leftIndices := make([]int, 0, left.size)
			for i := 0; i < half; i++ {
				if left.mask&(1<<i) != 0 {
					leftIndices = append(leftIndices, i+1)
				}
			}

			// Собираем индексы правого подмножества
			rightIndices := make([]int, 0, size)
			for i := 0; i < half; i++ {
				if mask&(1<<i) != 0 {
					rightIndices = append(rightIndices, i+half+1)
				}
			}

			// Выводим результат
			fmt.Println(len(leftIndices))
			for i, idx := range leftIndices {
				if i > 0 {
					fmt.Print(" ")
				}
				fmt.Print(idx)
			}
			fmt.Println()

			fmt.Println(len(rightIndices))
			for i, idx := range rightIndices {
				if i > 0 {
					fmt.Print(" ")
				}
				fmt.Print(idx)
			}
			fmt.Println()
			return
		}
	}

	// Если не нашли (не должно случиться по условию)
	fmt.Println("0\n\n0\n")
}
