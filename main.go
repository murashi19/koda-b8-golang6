package main

import (
	"fmt"
	"sync"
	"time"
)

type WaitingList struct {
	mu   sync.Mutex
	wg   sync.WaitGroup
	turn int
}

func main() {
	process := &WaitingList{
		turn: 1,
	}

	process.wg.Add(5)

	go Orders(process, 1, "Nasi Goreng", 5)
	go Orders(process, 2, "Mie Goreng", 2)
	go Orders(process, 3, "Kopi Luwak", 1)
	go Orders(process, 4, "Jus Apel", 1)
	go Orders(process, 5, "Nasi Mandhi", 3)

	process.wg.Wait()
}

func Orders(wl *WaitingList, myTurn int, menu string, processTime int) {
	defer wl.wg.Done()

	// Menunggu giliran
	for {
		wl.mu.Lock()
		if wl.turn == myTurn {
			break
		}
		wl.mu.Unlock()
		time.Sleep(time.Second)
	}

	time.Sleep(time.Second)
	fmt.Printf("\n#%d %s\n", myTurn, menu)

	// Proses pesanan
	for i := processTime; i >= 1; i-- {
		fmt.Printf("Proses memasak (%d)\n", i)
		time.Sleep(time.Second)
	}

	fmt.Printf("%s selesai...\n", menu)

	// Berikan giliran ke pesanan berikutnya
	wl.turn++
	wl.mu.Unlock()
	time.Sleep(time.Second)
}
