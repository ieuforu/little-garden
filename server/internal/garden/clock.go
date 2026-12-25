package garden

import (
	"context"
	"slices"
	"time"
)

type lifeEvent struct {
	Type     string      `json:"type"`
	GardenID int64       `json:"gardenId"`
	Revision int64       `json:"revision"`
	Life     *GardenLife `json:"life"`
}

// Like the flower slice, exported responses must not alias the live cache.
func (life *GardenLife) clone() *GardenLife {
	copyStories := func(stories []Story) []Story {
		out := slices.Clone(stories)
		for i := range out {
			out[i].Actors = slices.Clone(out[i].Actors)
		}
		return out
	}
	out := *life
	out.Stories = copyStories(life.Stories)
	for i := range out.Residents {
		r := &out.Residents[i]
		r.Bonds = slices.Clone(r.Bonds)
		r.Memories = copyStories(r.Memories)
	}
	return &out
}

// All state transitions and publications run under the same mutex as Plant.
// A time step does not consume a flower revision or persist a simulated visit.
func (e *Engine) advanceLife(now time.Time) {
	g := e.state.Garden
	if e.state.Life != nil && e.state.Life.Tick == g.tick(now) {
		return
	}
	e.state.Life = lifeAt(g, e.state.Flowers, now)
	if len(e.subs) > 0 {
		e.broadcast(lifeEvent{Type: "life", GardenID: g.ID, Revision: g.Revision, Life: e.state.Life})
	}
}

func (e *Engine) broadcastSnapshot() {
	e.state.Life = lifeAt(e.state.Garden, e.state.Flowers, time.Now())
	e.broadcast(e.state)
}

// RunLife runs once per server. Empty gardens with no observers need no work:
// the next subscription or GET reconstructs the intervening story directly.
func (e *Engine) RunLife(ctx context.Context) {
	for {
		e.mu.Lock()
		now := time.Now()
		g := e.state.Garden
		if len(e.subs) > 0 {
			e.advanceLife(now)
		}
		next := g.born.Add(time.Duration(g.tick(now)+1) * lifeStep)
		e.mu.Unlock()

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}
