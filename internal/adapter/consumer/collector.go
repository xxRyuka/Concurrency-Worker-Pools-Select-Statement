package consumer

import (
	"WorkerPoolsConcurrency/internal/core/domain"
	"fmt"
)

func CriticalLogs(resultsCh <-chan domain.LogResult) {
	for res := range resultsCh {
		fmt.Printf("kritik log : %+v\n", res)
	}

}
