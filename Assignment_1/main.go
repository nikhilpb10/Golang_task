package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

type Ticker struct {
	Symbol string
	Price  float64
}

func main() {
	tickers := []Ticker{{"APPL", 172.56}, {"GOOG", 2875.22}, {"INFY", 1400.03}}

	//ch := make(chan Ticker, 3)
	ch := make(chan Ticker)
	done := time.After(10 * time.Second)
	//wg := new(sync.WaitGroup)

	// counter := 0

	for _, ticker := range tickers {
		//wg.Add(1)
		go func(ticker Ticker) {
			for {
				time.Sleep(1 * time.Second)

				ch <- Ticker{ticker.Symbol, ticker.Price + rand.Float64()}
			}
			//wg.Done()
		}(ticker)
	}

	// value := <-ch
	// value2 := <-ch
	// value3 := <-ch

	// for {
	// 	fmt.Println(time.Now().Format("00:00:00"), value)
	// 	fmt.Println(time.Now().Format("00:00:00"), value2)
	// 	fmt.Println(time.Now().Format("00:00:00"), value3)
	// }

	// for {
	// 	select {
	// 	case value := <-ch:
	// 		fmt.Printf("[%s] %s: %.2f\n", time.Now().Format("15:04:05"), value.Symbol, value.Price)
	// 	case <-time.After(10 * time.Second):
	// 		fmt.Println("Simulation stopped")
	// 		//runtime.Goexit()
	// 	}
	// }

	//wg.Wait()

	for {
		select {
		case value := <-ch:
			fmt.Printf("[%s] %s: %.2f\n", time.Now().Format("03:04:05"), value.Symbol, value.Price)
		case t := <-done:
			fmt.Printf("Stopped after %d", t)
			return
		}
	}
}
