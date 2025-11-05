package main

import (
	"fmt"
	"time"

	"github.com/zlyuancn/rotate"
)

func callback(values []int) {
	fmt.Println(values)
}

func main() {
	r := rotate.NewRotate(callback)
	for i := 0; i < 3; i++ {
		r.Add(i)
	}

	time.Sleep(1500 * time.Millisecond)

	for i := 0; i < 13; i++ {
		r.Add(i)
	}

	time.Sleep(2 * time.Second)
}
