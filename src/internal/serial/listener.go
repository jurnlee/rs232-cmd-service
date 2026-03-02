package serial

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"time"

	goserial "go.bug.st/serial"
)

type Config struct {
	PortName      string
	BaudRate      int
	DataBits      int
	Parity        string
	StopBits      int
	ReadTimeoutMs int
}

type Listener struct {
	cfg Config
}

func NewListener(cfg Config) *Listener {
	return &Listener{cfg: cfg}
}

func (l *Listener) Run(ctx context.Context, out chan<- string, errCh chan<- error) {
	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		port, err := goserial.Open(l.cfg.PortName, &goserial.Mode{
			BaudRate: l.cfg.BaudRate,
			DataBits: l.cfg.DataBits,
			Parity:   toParity(l.cfg.Parity),
			StopBits: toStopBits(l.cfg.StopBits),
		})
		if err != nil {
			log.Printf("[serial] open failed port=%s err=%v retry_in=%s", l.cfg.PortName, err, backoff)
			sendErr(errCh, err)
			if !sleepOrDone(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff)
			continue
		}

		log.Printf("[serial] open success port=%s", l.cfg.PortName)
		_ = port.SetReadTimeout(time.Duration(l.cfg.ReadTimeoutMs) * time.Millisecond)
		backoff = time.Second
		l.readLoop(ctx, port, out, errCh)
		log.Printf("[serial] read loop ended port=%s, reconnecting", l.cfg.PortName)
		_ = port.Close()
	}
}

func (l *Listener) readLoop(ctx context.Context, port goserial.Port, out chan<- string, errCh chan<- error) {
	buf := make([]byte, 256)
	var acc bytes.Buffer
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		n, err := port.Read(buf)
		if err != nil {
			sendErr(errCh, err)
			return
		}
		if n == 0 {
			continue
		}

		acc.Write(buf[:n])
		for {
			raw := acc.Bytes()
			idx := bytes.IndexByte(raw, '\n')
			if idx < 0 {
				break
			}

			frame := strings.TrimRight(string(raw[:idx]), "\r")
			select {
			case out <- frame:
			case <-ctx.Done():
				return
			}

			rest := append([]byte(nil), raw[idx+1:]...)
			acc.Reset()
			acc.Write(rest)
		}
	}
}

func toParity(p string) goserial.Parity {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case "E":
		return goserial.EvenParity
	case "O":
		return goserial.OddParity
	default:
		return goserial.NoParity
	}
}

func toStopBits(v int) goserial.StopBits {
	if v == 2 {
		return goserial.TwoStopBits
	}
	return goserial.OneStopBit
}

func nextBackoff(curr time.Duration) time.Duration {
	n := curr * 2
	if n > 30*time.Second {
		return 30 * time.Second
	}
	return n
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func sendErr(errCh chan<- error, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	select {
	case errCh <- err:
	default:
	}
}
