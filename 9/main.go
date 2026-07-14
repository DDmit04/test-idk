package main

import (
	go_core_task "awesomeProject"
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

func genNums(ctc context.Context, outChan chan int) {
	defer close(outChan)
	for {
		select {
		case <-ctc.Done():
			fmt.Println("Nums done!")
			return
		default:
			value := rand.Intn(100)
			fmt.Println(fmt.Sprintf("Generated: %d", value))
			outChan <- value
			go_core_task.RandSleep()
		}
	}
}

func processNums(inChannel chan int, outChan chan float64) {
	defer close(outChan)
	for value := range inChannel {
		castVal := float64(value)
		castVal = math.Pow(castVal, 3)
		outChan <- castVal
	}
}

func readNums(inChan chan float64) {
	for value := range inChan {
		fmt.Println(fmt.Sprintf("Received: %f", value))
	}
}

func main() {

	numGenCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(go_core_task.WorkDurationSec)*time.Second,
	)
	defer cancel()

	numsChan := make(chan int)
	go genNums(numGenCtx, numsChan)

	outChan := make(chan float64)
	go processNums(numsChan, outChan)
	readNums(outChan)
}
