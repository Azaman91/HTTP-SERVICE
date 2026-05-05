package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Scan(&n)

	if n%2 == 0 {
		fmt.Println("Anya")
	} else {
		fmt.Println("Masha")
	}
}

/* задача 2

package main

import (
	"fmt"
)

func main() {
	var s string
	fmt.Scan(&s)

	l, r := 0, len(s)-1
	for l < r {
		if s[r] == 'a' && s[l] != s[r] {
			r--
			continue
		} else if s[l] != s[r] {
			fmt.Println("No")
			return
		}
		l++
		r--
	}
	fmt.Println("Yes")
}
*/

/* задача 3
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const MOD = 1_000_000_007

func Mod(a, b int) int {
	res := int(1)
	a %= MOD
	for b > 0 {
		if b&1 == 1 {
			res = (res * a) % MOD
		}
		a = (a * a) % MOD
		b >>= 1
	}
	return res
}

func main() {
	var n int
	var m int

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	scanner.Scan()
	n, _ = strconv.Atoi(scanner.Text())
	scanner.Scan()
	m, _ = strconv.Atoi(scanner.Text())

	m %= MOD

	if n == 1 {
		fmt.Println((m * (m - 1)) % MOD)
		return
	}

	k := (m*m%MOD - (3*m)%MOD + 3) % MOD
	if k < 0 {
		k += MOD
	}

	res := (m * (m - 1)) % MOD
	res = (res * Mod(k, n-1)) % MOD

	fmt.Println(res)
}
*/

/* задача 4
package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Scan(&n)
	m := make([]int, 0)
	for i := 0; i < n; i++ {
		var a int
		fmt.Scan(&a)
		m = append(m, a)
	}

	fmt.Println(Money(m))
}

func Money(m []int) int {
	l := 0
	res := 0
	sum := 0
	for r := 0; r < len(m); r++ {
		if r > 0 && m[r-1] > m[r] {
			l = r
			res += sum
			sum = 0
		}
		sum = max(sum, m[r]-m[l])
	}
	if sum != 0 {
		res += sum
	}
	return res
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

*/

/* задача 5
package main

import (
	"fmt"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Proverka(c byte) bool {
	return c == 'T' || c == 'O' || c == 'I'
}

func main() {
	var n int
	fmt.Scan(&n)
	var s string
	fmt.Scan(&s)

	mp := make([][]int, n)
	for i := range mp {
		mp[i] = make([]int, n)
		for j := range mp[i] {
			mp[i][j] = -1
		}
	}
	var dfs func(l, r int) int
	dfs = func(l, r int) int {
		if l >= r {
			return 0
		}
		if mp[l][r] != -1 {
			return mp[l][r]
		}

		res := 1 << 30

		if Proverka(s[l]) && Proverka(s[r]) && s[l] == s[r] {
			res = min(res, dfs(l+1, r-1))
		}

		res = min(res, dfs(l+1, r)+1)

		res = min(res, dfs(l, r-1)+1)

		if Proverka(s[r]) {
			res = min(res, dfs(l+1, r-1)+1)
		}

		if Proverka(s[l]) {
			res = min(res, dfs(l+1, r-1)+1)
		}
		if !Proverka(s[l]) && !Proverka(s[r]) {
			res = min(res, dfs(l+1, r-1)+1)
		} else if !Proverka(s[l]) {
			res = min(res, dfs(l+1, r-1)+1)
		} else if !Proverka(s[r]) {
			res = min(res, dfs(l+1, r-1)+1)
		}

		mp[l][r] = res
		return res
	}

	fmt.Println(dfs(0, n-1))
}
*/

/* задача 6

package main

import (
	"fmt"
	"sort"
)

func main() {
	var n, a, b int
	fmt.Scan(&a, &b, &n)

	type Candidate struct {
		x, y int
	}
	candidates := make([]Candidate, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&candidates[i].x, &candidates[i].y)
	}

	sort.Slice(candidates, func(i, j int) bool {
		return (candidates[i].x - candidates[i].y) > (candidates[j].x - candidates[j].y)
	})

	res := 0

	for mid := a; mid <= n-b; mid++ {
		l := make([]int, mid)
		for i := 0; i < mid; i++ {
			l[i] = candidates[i].x
		}
		sort.Sort(sort.Reverse(sort.IntSlice(l)))
		sumL := 0
		for i := 0; i < a; i++ {
			sumL += l[i]
		}

		r := make([]int, n-mid)
		for i := mid; i < n; i++ {
			r[i-mid] = candidates[i].y
		}
		sort.Sort(sort.Reverse(sort.IntSlice(r)))
		sumR := 0
		for i := 0; i < b; i++ {
			sumR += r[i]
		}

		res = max(res, sumL+sumR)
	}

	fmt.Println(res)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

*/

/* задача 7

package main

import "fmt"

func main() {
	var n int
	var x int64
	fmt.Scan(&n, &x)

	a := make([]int64, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	a = append(a, 1<<62)

	ans := int64(1 << 62)

	coins := func(s int64) int64 {
		res := int64(0)
		for j := n - 1; j >= 0; j-- {
			res += s / a[j]
			s %= a[j]
		}
		return res
	}
	for i := 0; i < n; i++ {

		ceil := ((x + a[i+1] - 1) / a[i+1]) * a[i+1]

		ans = min(ans, coins(ceil)+coins(ceil-x))
	}

	ans = min(ans, coins(x)+coins(0))

	fmt.Println(ans)
}

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

*/
