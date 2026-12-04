// Author: Bartosz Liberda
// Student Number: C00295791

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Place a barrier in this function --use atomic counter and channels
func doStuff(goNum int, arrived *atomic.Int64, max int, wg *sync.WaitGroup, gate1 chan bool, gate2 chan bool) bool {
	for range 2 {
		time.Sleep(time.Second)
		fmt.Println("Part A", goNum)

		//wait here until everyone has completed part A
		if arrived.Add(1) == int64(max) {
			for range max {
				gate1 <- true
			}
		}
		<-gate1

		fmt.Println("PartB", goNum)

		//wait here until everyone has completed part B before looping
		if arrived.Add(-1) == 0 {
			for range max {
				gate2 <- true
			}
		}
		<-gate2
	}
	wg.Done()
	return true
}

func main() {
	totalRoutines := 10
	var arrived atomic.Int64
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	gate1 := make(chan bool, totalRoutines)
	gate2 := make(chan bool, totalRoutines)
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, &arrived, totalRoutines, &wg, gate1, gate2)
	}
	wg.Wait() //wait for everyone to finish before exiting
}

// People who helped me: Ciaran O'Toole, Sam Geraghty
// People I helped: Ciaran O'Toole,  Sam Geraghty
