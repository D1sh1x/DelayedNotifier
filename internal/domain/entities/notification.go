package entities

import (
	"time"
)

type Notification struct {
	ID          string
	DelayedTime time.Time
	Content     string
	Type        string
}
