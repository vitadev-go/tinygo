package main

import (
	"runtime"
	"time"
)

func main() {
	println("Hello from TinyGo", runtime.Version(), "on PlayStation Vita")
	println("Unix time:", time.Now().UnixNano())
}
