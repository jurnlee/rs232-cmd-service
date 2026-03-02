package parser

import (
	"bytes"
	"encoding/hex"
	"fmt"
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
	textBuffer     string
	streamBuffer   []byte
	hexPattern     []byte
	hexMode        bool
}

func NewSignalParser(shutdownSignal string) *SignalParser {
	sig := strings.TrimSpace(shutdownSignal)
	pattern, ok := tryParseHexPattern(sig)
	return &SignalParser{
		shutdownSignal: sig,
		hexPattern:     pattern,
		hexMode:        ok,
	}
}

func (p *SignalParser) Parse(chunk []byte) (Event, bool) {
	if len(chunk) == 0 {
		return Event{}, false
	}

	if p.hexMode {
		p.streamBuffer = append(p.streamBuffer, chunk...)
		if len(p.streamBuffer) > 4096 {
			p.streamBuffer = p.streamBuffer[len(p.streamBuffer)-4096:]
		}
		if bytes.Contains(p.streamBuffer, p.hexPattern) {
			ev := Event{
				Type:       "ShutdownRequest",
				Raw:        formatHex(p.hexPattern),
				ReceivedAt: time.Now(),
			}
			p.streamBuffer = nil
			return ev, true
		}
		return Event{}, false
	}

	p.textBuffer += string(chunk)
	lines := strings.Split(p.textBuffer, "\n")
	if len(lines) < 2 {
		return Event{}, false
	}
	p.textBuffer = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		v := strings.TrimSpace(strings.TrimRight(line, "\r"))
		if v == "" {
			continue
		}
		if v == p.shutdownSignal {
			return Event{
				Type:       "ShutdownRequest",
				Raw:        v,
				ReceivedAt: time.Now(),
			}, true
		}
	}
	return Event{}, false
}

func tryParseHexPattern(signal string) ([]byte, bool) {
	s := strings.ReplaceAll(signal, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" || len(s)%2 != 0 {
		return nil, false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return nil, false
		}
	}
	out, err := hex.DecodeString(s)
	if err != nil || len(out) == 0 {
		return nil, false
	}
	return out, true
}

func formatHex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	var sb strings.Builder
	for i := range b {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(fmt.Sprintf("%02X", b[i]))
	}
	return sb.String()
}
