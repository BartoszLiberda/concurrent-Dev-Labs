// Author: Bartosz Liberda
// Student Number: C00295791

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func producer(id int, queue *[]int, itemsToMake int, wg *sync.WaitGroup, mutex *sync.Mutex, spaces chan bool, items chan bool) bool {
	for i := range itemsToMake {
		var X time.Duration
		X = time.Duration(rand.IntN(3))
		time.Sleep(X * time.Second) //wait random time amount

		val := (id * 10) + i + 1
		<-spaces //wait for an empty slot in the buffer

		mutex.Lock()
		*queue = append(*queue, val)
		fmt.Println("Producer", id, "produced:", val)
		mutex.Unlock()

		items <- true //signal that an item is ready to consume
	}
	wg.Done()
	return true
}

func consumer(id int, queue *[]int, wg *sync.WaitGroup, mutex *sync.Mutex, spaces chan bool, items chan bool) bool {
	for range items { //loop until items channel is closed and empty
		mutex.Lock()
		val := (*queue)[0]
		*queue = (*queue)[1:]
		fmt.Println("Consumer", id, "consumed:", val)
		mutex.Unlock()

		spaces <- true //free up a slot in the buffer

		var X time.Duration
		X = time.Duration(rand.IntN(4))
		time.Sleep(X * time.Second) //wait random time amount
	}
	wg.Done()
	return true
}

func main() {
	bufferSize := 5
	numProducers := 2
	numConsumers := 2
	itemsPerProducer := 5

	var queue []int
	var mutex sync.Mutex
	spaces := make(chan bool, bufferSize)
	items := make(chan bool, bufferSize)
	for range bufferSize { //start with all buffer slots available
		spaces <- true
	}

	var prodWg sync.WaitGroup
	var consWg sync.WaitGroup

	prodWg.Add(numProducers)
	for i := range numProducers { //create producer go Routines here
		go producer(i, &queue, itemsPerProducer, &prodWg, &mutex, spaces, items)
	}

	consWg.Add(numConsumers)
	for i := range numConsumers { //create consumer go Routines here
		go consumer(i, &queue, &consWg, &mutex, spaces, items)
	}

	prodWg.Wait() //wait until all producers finish
	close(items)  //let consumers finish once remaining items are drained
	consWg.Wait() //wait here until everyone is done
}

// People That Helped Me: Ciaran O'Toole, Sam Geraghty
// People That I Helped: Ciaran O'Toole, Sam Geraghty
