package main

import (
	"fmt"
	"time"
)

type leakybucket struct {
	capacity int
	leakrate time.Duration
	queue    chan int
	quit     chan struct{}
}

func newLeakyBucket(capacity int, rate time.Duration) *leakybucket {
	b := &leakybucket{
		capacity: capacity,
		leakrate: rate,
		queue:    make(chan int, capacity),
		quit:     make(chan struct{}),
	}
	go b.start()
	return b
}

func (b *leakybucket) start() {
	ticker := time.NewTicker(b.leakrate)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			select {
			case req := <-b.queue:
				fmt.Println("Processed Request:", req)
			default:
				// nothing to process
			}
		case <-b.quit:
			return
		}
	}
}

func (b *leakybucket) addrequest(req int) bool {
	select {
	case b.queue <- req:
		fmt.Println("Request added to queue:", req)
		return true
	default:
		fmt.Println("Request rejected (bucket full):", req)
		return false
	}
}

func (b *leakybucket) stop() {
	close(b.quit)
}

func main() {
	bucket := newLeakyBucket(5, 1*time.Second)

	for i := 0; i < 10; i++ {
		bucket.addrequest(i)
		time.Sleep(200 * time.Millisecond)
	}

	time.Sleep(5 * time.Second) // time to process leaks
	bucket.stop()
}
