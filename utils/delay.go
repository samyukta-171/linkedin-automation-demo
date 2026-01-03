package utils

import (
	"math/rand"
	"time"
)

func RandomDelay() {
	delay := rand.Intn(3) + 2
	time.Sleep(time.Duration(delay) * time.Second)
}
