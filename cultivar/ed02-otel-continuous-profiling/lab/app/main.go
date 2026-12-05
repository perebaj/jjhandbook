package main

import (
	"crypto/sha256"
	"log"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"sync"
	"time"
)

var (
	retainedMu sync.Mutex
	retained   [][]byte
)

func burnCPU() {
	var sum [32]byte
	for {
		for range 50000 {
			sum = sha256.Sum256(sum[:])
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func allocateHeap() {
	for {
		buf := make([]byte, 256*1024)
		for i := 0; i < len(buf); i += 4096 {
			buf[i] = byte(i)
		}
		retainedMu.Lock()
		if len(retained) < 40 {
			retained = append(retained, buf)
		} else {
			retained[0] = buf
		}
		retainedMu.Unlock()
		time.Sleep(15 * time.Millisecond)
	}
}

func contendMutex(id int) {
	for {
		retainedMu.Lock()
		time.Sleep(time.Millisecond)
		retainedMu.Unlock()
		time.Sleep(time.Duration(10+id) * time.Millisecond)
	}
}

func main() {
	runtime.SetMutexProfileFraction(5)
	runtime.SetBlockProfileRate(10000)

	go burnCPU()
	go allocateHeap()
	for i := range 6 {
		go contendMutex(i)
	}

	log.Println("demo-go-service listening for pprof on :6060")
	log.Fatal(http.ListenAndServe("0.0.0.0:6060", nil))
}
