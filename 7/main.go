package main

import (
	go_core_task "awesomeProject"
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func runGenGoroutine(ctx context.Context, out chan int, name string) {
	fmt.Println(fmt.Sprintf("Creating %s", name))
	for {
		select {
		case <-ctx.Done():
			fmt.Println(fmt.Sprintf("%s is done", name))
			close(out)
			return
		default:
			value := rand.Intn(100)
			fmt.Println(fmt.Sprintf("%s send value: \"%d\"", name, value))
			out <- value
			go_core_task.RandSleep()
		}
	}
}

func setupGoroutines(ctx context.Context, coroCount int) []chan int {
	channels := make([]chan int, 0, coroCount)
	for i := 0; i < coroCount; i++ {
		channel := make(chan int)
		channels = append(channels, channel)
		go runGenGoroutine(ctx, channel, fmt.Sprintf("Coro%d", i))
	}
	return channels
}

func mergedReader(ctx context.Context, wg *sync.WaitGroup, inChannel chan int) {
	var collected []int
	defer wg.Done()
	defer func() {
		fmt.Println(fmt.Sprintf("All values (%d): %v", len(collected), collected))
	}()
	for {
		select {
		case <-ctx.Done():
			return
		default:
			value, ok := <-inChannel
			if !ok {
				return
			}
			collected = append(collected, value)
			fmt.Println(fmt.Sprintf("Receive: \"%d\"", value))
		}
	}
}

func mergeWriter(ctx context.Context, wg *sync.WaitGroup, inChannel chan int, outChannel chan int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		default:
			value, ok := <-inChannel
			if !ok {
				return
			}
			outChannel <- value
		}
	}
}

func main() {

	goroutinesCount := 3

	generatorCtx, generatorCancel := context.WithTimeout(
		context.Background(),
		time.Duration(go_core_task.WorkDurationSec)*time.Second,
	)
	defer generatorCancel()

	inChannels := setupGoroutines(generatorCtx, goroutinesCount)
	outChannel := make(chan int)

	mergeCtx, mergeCancel := context.WithCancel(context.Background())
	defer mergeCancel()

	mergeWriterWg := sync.WaitGroup{}
	mergeWriterWg.Add(len(inChannels))

	for _, channel := range inChannels {
		go mergeWriter(mergeCtx, &mergeWriterWg, channel, outChannel)
	}

	mergeReaderWg := sync.WaitGroup{}
	mergeReaderWg.Add(1)
	go mergedReader(mergeCtx, &mergeReaderWg, outChannel)

	mergeWriterWg.Wait()
	close(outChannel)

	mergeReaderWg.Wait()

}
