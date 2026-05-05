package main

import (
	"fmt"
	"time"
)

func mine(n int, t chan int) {
	fmt.Printf("Поход в шахту %d Начался\n", n)
	time.Sleep(1 * time.Second)
	fmt.Printf("Поход в шахту %d закончился\n", n)
	t <- 10
	fmt.Println("Поход", n, "Уголь передал")
}
func main() {
	coal := 0

	initime := time.Now()

	t := make(chan int, 3)
	go mine(1, t)
	go mine(2, t)
	go mine(3, t)

	coal += <-t

	fmt.Printf("Добыли %d угля\n", coal)
	fmt.Println("Прошло время", time.Since(initime))
}
