package admin

import (
	"sync"
	"time"
)

type RoomRecord struct {
	Name            string    `json:"name"`
	Sid             string    `json:"sid"`
	CreatedAt       time.Time `json:"created_at"`
	PeakParticipants int      `json:"peak_participants"`
	LastCount       int       `json:"last_count"`
	LastSeenAt      time.Time `json:"last_seen_at"`
}

type RoomTracker struct {
	mu    sync.RWMutex
	rooms map[string]*RoomRecord
}

func NewRoomTracker() *RoomTracker {
	return &RoomTracker{
		rooms: make(map[string]*RoomRecord),
	}
}

func (t *RoomTracker) Track(room, sid string, count int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	r, ok := t.rooms[room]
	if !ok {
		r = &RoomRecord{
			Name:      room,
			Sid:       sid,
			CreatedAt: time.Now().UTC(),
		}
		t.rooms[room] = r
	}
	if sid != "" {
		r.Sid = sid
	}
	r.LastCount = count
	r.LastSeenAt = time.Now().UTC()
	if count > r.PeakParticipants {
		r.PeakParticipants = count
	}
}

func (t *RoomTracker) Snapshot() []RoomRecord {
	t.mu.RLock()
	defer t.mu.RUnlock()

	out := make([]RoomRecord, 0, len(t.rooms))
	for _, r := range t.rooms {
		out = append(out, *r)
	}
	return out
}

func (t *RoomTracker) Get(room string) *RoomRecord {
	t.mu.RLock()
	defer t.mu.RUnlock()
	r, ok := t.rooms[room]
	if !ok {
		return nil
	}
	c := *r
	return &c
}
