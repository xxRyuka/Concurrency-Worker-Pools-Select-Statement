package producer

import (
	"WorkerPoolsConcurrency/internal/core/domain"
	"fmt"
	"math/rand/v2"
)

func GenerateLog(count int, newLogsChannel chan<- domain.LogTask) {

	messages := []string{"Db Upd", "User Login", "user logout", "user added", "user deleted", "migration failed", "connection failed", "meraba", "mal safa"}
	for i := 1; i <= count; i++ {

		log := domain.LogTask{
			ID:      i,
			Level:   domain.Level(rand.IntN(4)),
			Message: messages[rand.IntN(len(messages))],
		}
		fmt.Printf("log :  %+v\n", log)
		newLogsChannel <- log
	}
	close(newLogsChannel)
}
