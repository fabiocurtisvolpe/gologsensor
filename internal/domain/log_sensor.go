package domain

import (
	"time"
)

type LogSensor struct {
	ID       string
	Mac      string
	DataHora time.Time
	S1       int64
	S2       int64
	S3       int64
}
type LogSensorRepository interface {
	Save(sensor LogSensor) error
}
