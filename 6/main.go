package main

import (
	go_core_task "awesomeProject"
	"context"
	"fmt"
	"math/rand"
	"time"
)

func numberGen(ctx context.Context, outChan chan<- int) {
	defer close(outChan)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			outChan <- rand.Intn(100)
			go_core_task.RandSleep()
		}
	}
}
func main() {
	numChan := make(chan int)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(go_core_task.WorkDurationSec)*time.Second,
	)
	defer cancel()

	go numberGen(ctx, numChan)

	for i := 0; i < 100; i++ {
		num, ok := <-numChan
		if !ok {
			fmt.Println("channel closed")
			return
		}
		fmt.Println(num)
	}
}
