// Author: Bartosz Liberda
// Student Number: C00295791

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func think(id int) {
	var X time.Duration
	X = time.Duration(rand.IntN(4))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Philosopher", id, "finished thinking")
}

func eat(id int) {
	var X time.Duration
	X = time.Duration(rand.IntN(4))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Philosopher", id, "finished eating")
}

func pickUpForks(id int, forks []sync.Mutex) {
	first := id
	second := (id + 1) % len(forks)
	if first > second { //pick lower-numbered fork first to avoid deadlock
		first, second = second, first
	}
	forks[first].Lock()
	forks[second].Lock()
}

func putDownForks(id int, forks []sync.Mutex) {
	left := id
	right := (id + 1) % len(forks)
	forks[left].Unlock()
	forks[right].Unlock()
}

func philosopher(id int, wg *sync.WaitGroup, forks []sync.Mutex) bool {
	for range 3 {
		think(id)
		pickUpForks(id, forks)
		eat(id)
		putDownForks(id, forks)
	}
	wg.Done()
	return true
}

func main() {
	numPhils := 5
	forks := make([]sync.Mutex, numPhils)
	var wg sync.WaitGroup
	wg.Add(numPhils)

	for i := range numPhils { //create the go Routines here
		go philosopher(i, &wg, forks)
	}

	wg.Wait() //wait here until everyone is done
}

// People That Helped Me: Ciaran O'Toole, Sam Geraghty
// People That I Helped: Ciaran O'Toole, Sam Geraghty
