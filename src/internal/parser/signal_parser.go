package parser

import (
	"strings"
	"time"
)

type Event struct {
	Type       string
	Raw        string
	ReceivedAt time.Time
}

type SignalParser struct {
	shutdownSignal string
}

func NewSignalParser(shutdownSignal string) *SignalParser {
	return &SignalParser{shutdownSignal: strings.TrimSpace(shutdownSignal)}
}

func (p *SignalParser) Parse(frame string) (Event, bool) {
	v := strings.TrimSpace(frame)
	if v == "" {
		return Event{}, false
	}
	if v != p.shutdownSignal {
		return Event{}, false
	}
	return Event{
		Type:       "ShutdownRequest",
		Raw:        v,
		ReceivedAt: time.Now(),
	}, true
}
