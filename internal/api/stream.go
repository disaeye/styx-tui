package api

import (
	"context"
	"errors"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

type StreamKind int

const (
	StreamTraffic StreamKind = iota
	StreamConnections
	StreamLogs
)

type StreamStatusMsg struct {
	Stream    StreamKind
	Connected bool
	Err       error
	Fatal     bool
}

type TrafficUpdateMsg TrafficSnapshot
type ConnectionsUpdateMsg ConnectionsSnapshot
type LogBatchMsg []LogEntry

type StreamHub struct {
	client  API
	send    func(tea.Msg)
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	mu      sync.Mutex
	started bool
	closed  bool
}

func NewStreamHub(client API, send func(tea.Msg)) *StreamHub {
	ctx, cancel := context.WithCancel(context.Background())
	return &StreamHub{client: client, send: send, ctx: ctx, cancel: cancel}
}

func (h *StreamHub) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.started {
		return nil
	}
	h.started = true
	h.wg.Add(3)
	go h.pumpTraffic()
	go h.pumpConnections()
	go h.pumpLogs()
	return nil
}

func (h *StreamHub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.mu.Unlock()
	h.cancel()
	h.wg.Wait()
}

func sleepBackoff(ctx context.Context, attempt int) bool {
	if attempt < 0 {
		attempt = 0
	}
	delay := time.Second * time.Duration(1<<min(attempt, 5))
	if delay > 30*time.Second {
		delay = 30 * time.Second
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (h *StreamHub) pumpTraffic() {
	defer h.wg.Done()
	attempt := 0
	for {
		ch, err := h.client.StreamTraffic(h.ctx)
		if h.ctx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, ErrUnauthorized) {
				if h.send != nil {
					h.send(StreamStatusMsg{Stream: StreamTraffic, Err: err, Fatal: true})
				}
				return
			}
			if h.send != nil {
				h.send(StreamStatusMsg{Stream: StreamTraffic, Err: err})
			}
			attempt++
			if !sleepBackoff(h.ctx, attempt) {
				return
			}
			continue
		}

		attempt = 0
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamTraffic, Connected: true})
		}
		for snap := range ch {
			if h.send != nil {
				h.send(TrafficUpdateMsg(snap))
			}
		}
		if h.ctx.Err() != nil {
			return
		}
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamTraffic, Connected: false})
		}
		attempt++
		if !sleepBackoff(h.ctx, attempt) {
			return
		}
	}
}

func (h *StreamHub) pumpConnections() {
	defer h.wg.Done()
	attempt := 0
	for {
		ch, err := h.client.StreamConnections(h.ctx)
		if h.ctx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, ErrUnauthorized) {
				if h.send != nil {
					h.send(StreamStatusMsg{Stream: StreamConnections, Err: err, Fatal: true})
				}
				return
			}
			if h.send != nil {
				h.send(StreamStatusMsg{Stream: StreamConnections, Err: err})
			}
			attempt++
			if !sleepBackoff(h.ctx, attempt) {
				return
			}
			continue
		}

		attempt = 0
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamConnections, Connected: true})
		}
		for snap := range ch {
			if h.send != nil {
				h.send(ConnectionsUpdateMsg(snap))
			}
		}
		if h.ctx.Err() != nil {
			return
		}
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamConnections, Connected: false})
		}
		attempt++
		if !sleepBackoff(h.ctx, attempt) {
			return
		}
	}
}

func (h *StreamHub) pumpLogs() {
	defer h.wg.Done()
	attempt := 0
	for {
		ch, err := h.client.StreamLogs(h.ctx)
		if h.ctx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, ErrUnauthorized) {
				if h.send != nil {
					h.send(StreamStatusMsg{Stream: StreamLogs, Err: err, Fatal: true})
				}
				return
			}
			if h.send != nil {
				h.send(StreamStatusMsg{Stream: StreamLogs, Err: err})
			}
			attempt++
			if !sleepBackoff(h.ctx, attempt) {
				return
			}
			continue
		}

		attempt = 0
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamLogs, Connected: true})
		}
		var batch []LogEntry
		batchTicker := time.NewTicker(200 * time.Millisecond)
		flush := func() {
			if len(batch) > 0 && h.send != nil {
				h.send(LogBatchMsg(batch))
				batch = nil
			}
		}

	drainLoop:
		for {
			select {
			case <-h.ctx.Done():
				batchTicker.Stop()
				flush()
				return
			case <-batchTicker.C:
				flush()
			case entry, ok := <-ch:
				if !ok {
					batchTicker.Stop()
					flush()
					break drainLoop
				}
				batch = append(batch, entry)
				if len(batch) >= 20 {
					flush()
				}
			}
		}
		if h.ctx.Err() != nil {
			return
		}
		if h.send != nil {
			h.send(StreamStatusMsg{Stream: StreamLogs, Connected: false})
		}
		attempt++
		if !sleepBackoff(h.ctx, attempt) {
			return
		}
	}
}
