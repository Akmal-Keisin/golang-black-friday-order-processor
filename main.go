package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Order struct {
	OrderID int
}

func worker(workerId int, orders <-chan Order, ctx context.Context, wg *sync.WaitGroup, mu *sync.Mutex, totalRevenue *int) {
	defer wg.Done()

	for {
		select {
		case order, ok := <-orders:

			if !ok {
				fmt.Printf("Worker %d sees no more orders. Going home early! \n", workerId)
				return
			}

			time.Sleep(time.Millisecond * 500)

			mu.Lock()
			*totalRevenue += 100
			mu.Unlock()

			fmt.Printf("Worker %d proceed order %d \n", workerId, order.OrderID)

		case <-ctx.Done():
			fmt.Printf("Worker %d shutting down! \n", workerId)
			return
		}
	}
}

func main() {
	var totalRevenue int
	var wg sync.WaitGroup
	var mu sync.Mutex

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)

	defer cancel()

	queue := make(chan Order, 15)

	for i := 1; i <= 15; i++ {
		queue <- Order{OrderID: i}
	}

	close(queue)

	fmt.Println("Main: Starting the Black Friday workers...")
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, queue, ctx, &wg, &mu, &totalRevenue)
	}

	wg.Wait()
	fmt.Println("-------------------------------------------------")
	fmt.Printf("Main: System Shutdown. Total Revenue: $%d\n", totalRevenue)
}
