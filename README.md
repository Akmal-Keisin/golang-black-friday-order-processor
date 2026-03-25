# Black Friday Order Processor

## Description
This project is a backend development challenge to practice my knowledge about Golang concurrency programming. This project cover some of golang features that I just learnt like : 
- Goroutines
- Channels
- Wait Groups
- Select statement
- Context
- Mutexes.

I hope, by doing this challenge, I can understand more about concurrency programing in golang.

## Scenario
Your e-commerce site is getting hammered with traffic. You have a backlog of 15 orders that need to be processed. However, your database is under heavy load, so you are only allowed to have 3 workers processing orders at the exact same time.

Furthermore, the server is scheduled for a mandatory reboot in exactly 2 seconds. The workers must process as many orders as they can, safely add the money to the company's total revenue, and gracefully shut down when the 2-second alarm sounds—even if there are still orders left in the queue!

Your Architecture Requirements :
- The Data: Create a shared variable totalRevenue (an integer) to track the money made.
- The Queue (Channel): Create a buffered channel to hold the 15 simulated orders.
- The Workers (Goroutines): Spawn exactly 3 worker goroutines. They should constantly pull orders from the channel.
- The Safe (Mutex): Every time a worker finishes an order, they must safely lock a Mutex, add 100 to the totalRevenue, and unlock it.
- The Alarm (Context & Select): Create a context with a 2-second timeout. Inside your worker loop, use a select statement to either process an order OR catch the ctx.Done() signal to gracefully return.
- The Foreman (WaitGroup): Use a WaitGroup to ensure the main function waits for all 3 workers to acknowledge the timeout and shut down before printing the final revenue.

## Task Template
```
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// The worker function you need to complete
func worker(workerID int, orders <-chan int, ctx context.Context, wg *sync.WaitGroup, mu *sync.Mutex, totalRevenue *int) {
	// TODO 1: Tell the WaitGroup this worker is done when the function exits
	
	for {
		// TODO 2: Use a select statement here
		// Case A: You receive an order from the 'orders' channel.
		//         - Simulate processing by sleeping for 500 milliseconds.
		//         - Safely lock the Mutex, add 100 to *totalRevenue, and unlock it.
		//         - Print "Worker X processed order Y"
		// Case B: The context receives the Done() signal.
		//         - Print "Worker X shutting down!"
		//         - Break out of the loop/return.
	}
}

func main() {
	// 1. Set up the tools
	var totalRevenue int
	var wg sync.WaitGroup
	var mu sync.Mutex

	// TODO 3: Create a Context with a 2-second timeout
	
	// TODO 4: Create a buffered channel of integers (capacity 15) for the orders
	
	// 2. Load the orders into the channel
	for i := 1; i <= 15; i++ {
		// TODO 5: Send the order ID 'i' into the channel
	}
	// TODO 6: Close the channel since no more orders will be added

	// 3. Start the 3 workers
	fmt.Println("Main: Starting the Black Friday workers...")
	for i := 1; i <= 3; i++ {
		// TODO 7: Add to the WaitGroup and spawn the worker goroutine
	}

	// 4. Wait for everyone to finish safely
	// TODO 8: Tell the WaitGroup to block/wait right here

	// 5. Print the final results!
	fmt.Println("-------------------------------------------------")
	fmt.Printf("Main: System Shutdown. Total Revenue: $%d\n", totalRevenue)
}
```

## Expected Output
```
Main: Starting the Black Friday workers...
Worker 3 processed order 3
Worker 1 processed order 1
Worker 2 processed order 2
... [more orders processing] ...
Worker 3 processed order 12
Worker 1 shutting down!
Worker 2 shutting down!
Worker 3 shutting down!
-------------------------------------------------
Main: System Shutdown. Total Revenue: $1200
```