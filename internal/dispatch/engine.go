package dispatch

import (
	"fmt"
	"math/rand"
	"time"
)

func StartWorkerPool(numWorkers int, queue chan Order, repo *Repository) {
	for i := 1; i <= numWorkers; i++ {
		go startWorker(i, queue, repo)
	}
}

func startWorker(workerID int, queue chan Order, repo *Repository) {

	fmt.Printf("👱🏻‍♂️ [Dispatch worker #%d] Ready and monitoring the order pipeline..\n", workerID)

	for order := range queue {

		fmt.Printf("🔍 [Worker #%d] Processing Order #%d from %s. Simulating nearby GPS rider search...\n", workerID, order.Id, order.Restaurant)

		time.Sleep(2000 * time.Millisecond)

		assignedDriverID := rand.Intn(9000) + 1000

		updatedOrder, err := repo.AssignDriver(order.Id, assignedDriverID)

		if err != nil {
			fmt.Printf("❌ [Worker #%d] Database matching update failed for Order #%d: %v\n", workerID, order.Id, err)
			continue
		}

		fmt.Printf("✅ [SUCCESS] Order #%d Dispatched! Driver #%d is racing to %s! 🔥\n",
			updatedOrder.Id, assignedDriverID, updatedOrder.Restaurant)

	}
}
