package stealth

import (
	"math/rand"
	"time"
)

func RandomDelay(min, max int) {
	d := rand.Intn(max-min+1) + min
	time.Sleep(time.Duration(d) * time.Second)
}
