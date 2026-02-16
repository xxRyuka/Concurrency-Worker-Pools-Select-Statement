package service

import (
	"WorkerPoolsConcurrency/internal/core/domain"
	"fmt"
	"sync"
	"time"
)

func WorkerAnalysis(id int, newLogsChan <-chan domain.LogTask, resultsChan chan<- domain.LogResult, wg *sync.WaitGroup) {
	fmt.Printf("Worker %d Başlatıldı \n", id)
	defer wg.Done()
	for log := range newLogsChan {
		fmt.Printf("Analiz Worker Çalısıyor [workerID= %d] : %+v Analiz Ediliyor \n", id, log)
		time.Sleep(500 * time.Millisecond)

		logResult := domain.LogResult{
			WorkerID:   id,
			LogID:      log.ID,
			DetectedAt: time.Now(),
		}
		if log.Level == domain.Critical {
			fmt.Printf("Kritik Log Yakalandı %+v \n", log)
			time.Sleep(200 * time.Millisecond)
			resultsChan <- logResult
		}
	}
}
