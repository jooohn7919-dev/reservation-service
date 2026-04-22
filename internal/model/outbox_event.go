package model

import "encoding/json"

type OutboxEvent struct {
	ID        string
	EventType string
	PayLoad   json.RawMessage
}
