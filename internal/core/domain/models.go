package domain

import "time"

type Level int

const (
	_ Level = iota
	Info
	Warning
	Critical
)

func (l Level) String() string {
	levels := []string{"UNKNOWN", "INFO", "WARNING", "CRITICAL"}

	if l < Info || l > Critical {
		return levels[0]
	}

	return levels[l]
}

type LogTask struct {
	ID      int
	Level   Level
	Message string
}

type LogResult struct {
	WorkerID   int
	LogID      int
	DetectedAt time.Time
}
