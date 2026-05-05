package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	i int
	l *Node
	r *Node
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	w := make([]int, n+1)
	scanner.Scan()
	p := strings.Split(scanner.Text(), " ")
	for i := 1; i <= n; i++ {
		w[i], _ = strconv.Atoi(p[i-1])
	}
	pref := make([]int, n+1)
	for i := 1; i <= n; i++ {
		pref[i] = pref[i-1] + w[i]
	}

	W := func(i, j int) int {
		if i > j {
			return 0
		}
		return pref[j] - pref[i-1]
	}

	dp := make([][]int, n+2)
	b := make([][][]int, n+2)
	for i := 0; i <= n+1; i++ {
		dp[i] = make([]int, n+2)
		b[i] = make([][]int, n+2)
	}

	for length := 1; length <= n; length++ {
		for i := 1; i+length-1 <= n; i++ {
			j := i + length - 1
			minV := math.MaxInt64
			var rot []int
			sum := W(i, j)
			for r := i; r <= j; r++ {
				c := dp[i][r-1] + dp[r+1][j] + sum
				if c < minV {
					minV = c
					rot = []int{r}
				} else if c == minV {
					rot = append(rot, r)
				}
			}
			dp[i][j] = minV
			b[i][j] = rot
		}
	}

	var dfs func(i, j int) []*Node
	dfs = func(i, j int) []*Node {
		if i > j {
			return []*Node{nil}
		}
		var res []*Node
		for _, r := range b[i][j] {
			leftTrees := dfs(i, r-1)
			rightTrees := dfs(r+1, j)
			for _, left := range leftTrees {
				for _, right := range rightTrees {
					node := &Node{
						i: r,
						l: left,
						r: right,
					}
					res = append(res, node)
				}
			}
		}
		return res
	}

	trees := dfs(1, n)

	fmt.Println(len(trees))

	for _, tree := range trees {
		printTree(tree)
		fmt.Println()
	}
}

func printTree(root *Node) {
	if root == nil {
		return
	}

	var result []string
	var traverse func(*Node)
	traverse = func(node *Node) {
		if node == nil {
			return
		}
		result = append(result, strconv.Itoa(node.i))
		traverse(node.l)
		traverse(node.r)
	}

	traverse(root)
	fmt.Print(strings.Join(result, " "))
}
