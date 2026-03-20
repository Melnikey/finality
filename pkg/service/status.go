package service

import (
	"time"

	"main.go/pkg/structurs"
)

func StatusDone(task *structs.Task, now time.Time) (bool, error) {
	if task.Repeat == "" {
		return true, nil
	}
	NextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return false, err
	}
	task.Date = NextDate
	return false, nil
}