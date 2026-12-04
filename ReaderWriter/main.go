// Author: Bartosz Liberda
// Student Number: C00295791

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func reader(id int, readCount *int, data *int, wg *sync.WaitGroup, mutex *sync.Mutex, roomEmpty chan bool, turnstile chan bool) bool {
	for range 3 {
		var X time.Duration
		X = time.Duration(rand.IntN(3))
		time.Sleep(X * time.Second) //wait random time amount

		<-turnstile //wait if a writer is waiting or writing
		turnstile <- true

		mutex.Lock()
		*readCount++
		if *readCount == 1 {
			<-roomEmpty //first reader blocks writers from entering
		}
		mutex.Unlock()

		fmt.Println("Reader", id, "read:", *data)
		time.Sleep(time.Second)

		mutex.Lock()
		*readCount--
		if *readCount == 0 {
			roomEmpty <- true //last reader lets waiting writers in
		}
		mutex.Unlock()
	}
	wg.Done()
	return true
}

func writer(id int, data *int, wg *sync.WaitGroup, roomEmpty chan bool, turnstile chan bool) bool {
	for round := range 3 {
		var X time.Duration
		X = time.Duration(rand.IntN(4))
		time.Sleep(X * time.Second) //wait random time amount

		<-turnstile //stop new readers from entering ahead of this writer
		<-roomEmpty //wait until all active readers finish

		*data = (id * 10) + round + 1
		fmt.Println("Writer", id, "wrote:", *data)
		time.Sleep(time.Second)

		turnstile <- true
		roomEmpty <- true
	}
	wg.Done()
	return true
}

func main() {
	numReaders := 5
	numWriters := 2
	readCount := 0
	sharedData := 0

	var mutex sync.Mutex
	roomEmpty := make(chan bool, 1)
	turnstile := make(chan bool, 1)
	roomEmpty <- true
	turnstile <- true

	var wg sync.WaitGroup
	wg.Add(numReaders + numWriters)

	for i := range numReaders { //create reader go Routines here
		go reader(i, &readCount, &sharedData, &wg, &mutex, roomEmpty, turnstile)
	}
	for i := range numWriters { //create writer go Routines here
		go writer(i, &sharedData, &wg, roomEmpty, turnstile)
	}

	wg.Wait() //wait here until everyone is done
}

// People That Helped Me: Ciaran O'Toole, Sam Geraghty
// People That I Helped: Ciaran O'Toole, Sam Geraghty
