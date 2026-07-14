package main

import (
	go_core_task "awesomeProject"
	"context"
	"testing"
	"time"
)

func Test_numberGen(t *testing.T) {
	numChan := make(chan int)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(go_core_task.WorkDurationSec)*time.Second,
	)

	defer cancel()

	go numberGen(ctx, numChan)

	var res []int
	for i := 0; i < 100; i++ {
		num, ok := <-numChan
		if !ok {
			break
		}
		res = append(res, num)
	}

	if len(res) == 0 {
		t.Errorf("numberGen() no nums")
	}
}
