package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var length int = 1 + rand.Intn(20)
	b := make([]byte, length)
	for i := 0; i < length; i++ {
		pos := rand.Intn(len(charset))
		b[i] = charset[pos]
	}
	s := string(b)
	for true {
		time.Sleep(5 * time.Second)
		fmt.Println(time.Now(), s)
	}

}
