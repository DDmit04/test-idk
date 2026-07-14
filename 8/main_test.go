package main

import (
	go_core_task "awesomeProject"
	"slices"
	"sort"
	"sync"
	"testing"
)

func TestSemaphore_Add(t *testing.T) {
	tests := []struct {
		name        string
		capacity    int
		expectedCap int
	}{
		{
			name:        "Add",
			capacity:    1,
			expectedCap: 1,
		},
		{
			name:        "Add more",
			capacity:    10,
			expectedCap: 10,
		},
		{
			name:        "Add zero",
			capacity:    0,
			expectedCap: 0,
		},
		{
			name:        "Add negative",
			capacity:    -1,
			expectedCap: 0,
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			s := NewSemaphore()
			s.Add(tCase.capacity)
			if s.counter == nil {
				if tCase.expectedCap != 0 {
					t.Errorf("Add() = %v, want %v", *s.counter, tCase.expectedCap)
				}
			} else {
				if *s.counter != tCase.expectedCap {
					t.Errorf("Add() = %v, want %v", *s.counter, tCase.expectedCap)
				}
			}
		})
	}
}

func TestSemaphore_Done(t *testing.T) {
	tests := []struct {
		name        string
		initialCup  int
		Dones       int
		expectedCap int
	}{
		{
			name:        "Done",
			initialCup:  1,
			Dones:       1,
			expectedCap: 0,
		},
		{
			name:        "Done more",
			initialCup:  10,
			Dones:       10,
			expectedCap: 0,
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			s := NewSemaphore()
			s.Add(tCase.initialCup)

			for range tCase.Dones {
				s.Done()
			}

			if tCase.expectedCap != *s.counter {
				t.Errorf("Done() = %v, want %v", s.counter, tCase.expectedCap)
			}
		})
	}

}

func TestSemaphore_DoneTooMatch(t *testing.T) {

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
			return
		}
	}()

	s := NewSemaphore()
	*s.counter = 1
	s.Done()
	s.Done()

}

func TestSemaphore_Wait(t *testing.T) {

	tests := []struct {
		name     string
		workers  int
		expected []int
	}{
		{
			name:     "Wait",
			workers:  1,
			expected: []int{0},
		},
		{
			name:     "Wait more",
			workers:  5,
			expected: []int{0, 1, 2, 3, 4},
		},
		{
			name:     "Wait zero",
			workers:  0,
			expected: []int{},
		},
	}

	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			lock := sync.Mutex{}
			sm := NewSemaphore()
			sm.Add(tCase.workers)
			var result []int
			for i := 0; i < tCase.workers; i++ {
				go func() {
					go_core_task.RandSleep()
					lock.Lock()
					result = append(result, i)
					lock.Unlock()
					sm.Done()
				}()
			}

			expected := tCase.expected
			sm.Wait()

			sort.Ints(result)
			sort.Ints(expected)
			if !slices.Equal(result, expected) {
				t.Errorf("Wait() = %v, want %v", result, expected)
			}
		})
	}
}
