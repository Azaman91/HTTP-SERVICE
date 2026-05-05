package miners

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func works(ctx context.Context,
	wg *sync.WaitGroup,
	punkt chan<- int,
	number, kolvo int) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Рабочий %d закончил рабочий день\n", number)
			return
		default:
			fmt.Printf("Рабочий %d начал копать уголь\n", number)
			time.Sleep(1 * time.Second)
			fmt.Printf("Рабочий %d накопал %d угля\n", number, kolvo)

			punkt <- kolvo
		}
	}
}

func Foo(ctx context.Context, n int) chan int {
	var wg *sync.WaitGroup

	inv := make(chan int)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go works(ctx, wg, inv, i, i+10)
	}

	go func() {
		wg.Wait()
		close(inv)
	}()
	return inv
}
