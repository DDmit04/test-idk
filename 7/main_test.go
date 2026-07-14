package main

import (
	"context"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"
)

func Test_createGoroutine(t *testing.T) {
	type args struct {
		out  chan int
		name string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "createGoroutine",
			args: args{
				out:  make(chan int),
				name: "goroutine",
			},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {

			workTimeSec := 5
			ctx, cancel := context.WithTimeout(context.Background(), time.Duration(workTimeSec)*time.Second)
			defer cancel()

			go runGenGoroutine(ctx, tCase.args.out, tCase.args.name)

		testLoop:
			for {
				select {
				case _, ok := <-tCase.args.out:
					if !ok {
						break testLoop
					}
				}
			}
		})
	}
}

func Test_mergeWriter(t *testing.T) {
	tests := []struct {
		name       string
		valuesSets [][]int
		expected   []int
	}{
		{
			name: "mergeWriter",
			valuesSets: [][]int{
				{1, 2, 3},
				{4, 5, 6},
				{7, 8, 9},
			},
			expected: []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
		},
		{
			name: "mergeWriter one channel",
			valuesSets: [][]int{
				{1, 2, 3},
			},
			expected: []int{1, 2, 3},
		},
		{
			name: "mergeWriter diff order",
			valuesSets: [][]int{
				{1, 2, 3},
				{4, 5, 6},
				{7, 8, 9},
			},
			expected: []int{7, 4, 5, 8, 6, 1, 2, 3, 9},
		},
		{
			name:       "mergeWriter no values",
			valuesSets: [][]int{},
			expected:   []int{},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {

			inChannels := make([]chan int, 0, len(tCase.valuesSets))
			outChan := make(chan int)

			workTimeSec := 5
			ctx, cancel := context.WithTimeout(context.Background(), time.Duration(workTimeSec)*time.Second)
			defer cancel()

			//запускаем горутины, которые пишут наши данные в несколько каналов
			for _, valuesSet := range tCase.valuesSets {
				newInChan := make(chan int)
				inChannels = append(inChannels, newInChan)
				go func() {
					for _, val := range valuesSet {
						newInChan <- val
					}
					close(newInChan)
				}()
			}

			wg := &sync.WaitGroup{}
			wg.Add(len(inChannels))

			//запускаем объеденители каналов
			for _, channel := range inChannels {
				go mergeWriter(ctx, wg, channel, outChan)
			}

			timeout := time.After(time.Duration(workTimeSec+1) * time.Second)

			testWg := &sync.WaitGroup{}
			testWg.Add(1)
			// ожидаем, что объеденители запишут все значения в 1 канал
			resVaslues := make([]int, 0)
			go func() {
				for {
					select {
					case value, ok := <-outChan:
						if !ok {
							testWg.Done()
							return
						}
						resVaslues = append(resVaslues, value)
					case <-timeout:
						t.Errorf("mergeWriter() too long")
						testWg.Done()
						return
					}
				}
			}()

			wg.Wait()
			close(outChan)

			testWg.Wait()

			sort.Ints(resVaslues)
			sort.Ints(tCase.expected)
			if !slices.Equal(resVaslues, tCase.expected) {
				t.Errorf("mergeWriter() = %v, want %v", resVaslues, tCase.expected)
			}

		})

	}
}
