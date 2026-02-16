package main

import (
	"WorkerPoolsConcurrency/internal/adapter/producer"
	"WorkerPoolsConcurrency/internal/core/domain"
	"WorkerPoolsConcurrency/internal/service"
	"fmt"
	"sync"
	"time"
)

func GetTask() domain.LogTask {
	return domain.LogTask{
		ID:      9999,
		Level:   domain.Warning,
		Message: "selam",
	}
}
func main() {

	deneme := GetTask()

	fmt.Println(deneme)

	var wg sync.WaitGroup
	newLogsCh := make(chan domain.LogTask)
	resultsCh := make(chan domain.LogResult)
	go producer.GenerateLog(9, newLogsCh)

	wg.Add(5)
	// iscileri baslatmak için
	for i := 1; i <= 5; i++ {
		go service.WorkerAnalysis(i, newLogsCh, resultsCh, &wg)
	}

	//for k := range newLogsCh {
	//	fmt.Printf("reading ch : %+v\n", k)
	//}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	//consumer.CriticalLogs(resultsCh)

	for {
		select {
		case res, ok := <-resultsCh:
			if !ok {
				fmt.Println("kanal BAŞARIYLA  kapandı ")
				return
			}
			fmt.Printf("kritik log : WorkerID : [%d] ,LogID: [%d]  ", res.WorkerID, res.LogID)

		case <-time.After(1 * time.Second):
			fmt.Println(" ZAMAN AŞIMI! Sistem çok yavaş, fişi çekiyorum.")
			return // Programı zorla bitir
		}
	}
}
