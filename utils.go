package go_core_task

import (
	"math/rand"
	"time"
)

const (
	SleepRandSec    = 3
	WorkDurationSec = 5
)

func RandSleep() {
	time.Sleep(time.Duration(rand.Intn(SleepRandSec)) * time.Second)
}
