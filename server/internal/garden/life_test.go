package garden

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func testWorld() Garden {
	return Garden{ID: 8, born: time.Date(2026, 3, 14, 7, 12, 55, 900123000, time.UTC)}
}

func near(g Garden, r Resident, palette int, tick int64) Flower {
	return Flower{ID: fmt.Sprintf("test-%d", palette), GardenID: g.ID, Palette: palette,
		X: r.X + 30, Y: r.Y + 30, CreatedAt: g.born.Add(time.Duration(tick)*lifeStep + time.Second).Format(time.RFC3339Nano)}
}

func bondWith(r Resident, id string) int {
	for _, b := range r.Bonds {
		if b.ID == id {
			return b.Level
		}
	}
	return 0
}

func TestNearbyFlowerInspiresTheResidentAndAThreeTurnStory(t *testing.T) {
	g := testWorld()
	first := lifeAt(g, nil, g.born)
	for i, r := range first.Residents {
		for palette, color := range colors {
			f := near(g, r, palette, 0)
			plants := []Flower{f}
			before := lifeAt(g, plants, g.born)
			if !reflect.DeepEqual(before, first) {
				t.Fatal("a future flower changed history")
			}
			response := lifeAt(g, plants, g.born.Add(time.Second))
			reaction := response.Stories[0]
			if reaction.FlowerID != f.ID || !slices.Equal(reaction.Actors, []string{r.ID}) ||
				!strings.Contains(reaction.Text, color) || !strings.Contains(reaction.Text, area(f.X, f.Y)) ||
				!strings.Contains(response.Residents[i].Thought, color) ||
				response.Residents[i].Memories[0].ID != reaction.ID {
				t.Fatalf("%s did not notice %s: %+v", r.Name, color, reaction)
			}
			// A return after a minute and a half reconstructs the whole arc.
			later := lifeAt(g, plants, g.born.Add(3*lifeStep))
			invite, reply, end := later.Stories[2], later.Stories[1], later.Stories[0]
			if invite.FlowerID != f.ID || reply.FlowerID != f.ID || end.FlowerID != f.ID ||
				invite.Actors[0] != r.ID || reply.Actors[1] != r.ID ||
				!slices.Equal(invite.Actors, end.Actors) || reply.Actors[0] != invite.Actors[1] ||
				later.Stories[3].ID != reaction.ID {
				t.Fatalf("not a continuing story: %+v", later.Stories)
			}
			partner := invite.Actors[1]
			if favorites[palette] != i && partner != neighbors[favorites[palette]].id {
				t.Fatal("friend's favorite color ignored")
			}
			next := lifeAt(g, plants, g.born.Add(lifeStep))
			if bondWith(next.Residents[i], partner) != 2 || bondWith(later.Residents[i], partner) != 3 {
				t.Fatal("the invitation and shared memory should both strengthen friendship")
			}
		}
	}
}

func TestGardenClockCatchUpAndDeterminism(t *testing.T) {
	g := testWorld()
	seenSurprise := false
	for i := int64(0); i < 240; i++ {
		now := g.born.Add(time.Duration(i) * lifeStep)
		life := lifeAt(g, nil, now)
		if life.Tick != i || life.NextAt != now.Add(lifeStep).Format(time.RFC3339Nano) ||
			life.Phase != [...]string{"morning", "day", "dusk", "night"}[phaseAt(i)] {
			t.Fatalf("clock state at %d: %+v", i, life)
		}
		if len(life.Stories) == 0 || len(life.Stories) > storyLimit {
			t.Fatal("unbounded garden journal")
		}
		for _, story := range life.Stories {
			if strings.Contains(story.Text, "萤火虫") {
				seenSurprise = true
			}
			if story.FlowerID != "" {
				t.Fatal("simulated a flower in an empty garden")
			}
		}
		for j, r := range life.Residents {
			if len(r.Bonds) != 2 || len(r.Memories) == 0 || len(r.Memories) > memoryLimit ||
				r.X < 750 || r.X > 1650 || r.Y < 480 || r.Y > 1100 || r.Thought == "" {
				t.Fatalf("bad state at %d: %+v", i, r)
			}
			for k, peer := range life.Residents {
				if j == k {
					continue
				}
				level := bondWith(r, peer.ID)
				if level < 1 || level > 5 || bondWith(peer, r.ID) != level ||
					math.Hypot(peer.X-r.X, peer.Y-r.Y) < 245 {
					t.Fatal("inconsistent relationship or overlapping residents")
				}
			}
		}
	}
	if !seenSurprise || lifeAt(g, nil, g.born.Add(24*lifeStep)).Phase != "morning" {
		t.Fatal("expected a repeating day and occasional surprises")
	}

	plants := make([]Flower, Capacity)
	for i := range plants {
		plants[i] = Flower{ID: fmt.Sprint(i), GardenID: g.ID, Seed: uint32(i), Palette: i % 4,
			X: float64(i%30)*70 + 60, Y: 500, CreatedAt: g.born.Add(time.Duration(i) * time.Hour).Format(time.RFC3339Nano)}
	}
	longAfter := g.born.AddDate(50, 0, 0)
	first := lifeAt(g, plants, longAfter)
	slices.Reverse(plants)
	again := lifeAt(g, plants, longAfter)
	if !reflect.DeepEqual(first, again) || first.Tick < 50000000 || len(first.Stories) != storyLimit {
		t.Fatal("time jump or restored flower order changed the reconstruction")
	}
	plants[0].GardenID = 99
	if !reflect.DeepEqual(lifeAt(g, plants, longAfter), lifeAt(g, plants[1:], longAfter)) {
		t.Fatal("a previous garden leaked into this one")
	}
}

func TestLifeReloadModerationAndNewGarden(t *testing.T) {
	ctx := context.Background()
	store, e, _ := setup(t)
	sub := e.SubscribeLife()
	<-sub.Events
	result, err := e.Plant(ctx, "private-visitor", sample("private-request"))
	if err != nil {
		t.Fatal(err)
	}
	data := <-sub.Events
	if strings.Contains(string(data), "private-") {
		t.Fatal("private metadata leaked")
	}
	var event PlantResult
	if json.Unmarshal(data, &event) != nil || !reflect.DeepEqual(event.Life, result.Life) ||
		event.Life.Stories[0].FlowerID != result.Flower.ID {
		t.Fatal("inconsistent planting reaction")
	}
	again, err := e.Plant(ctx, "private-visitor", sample("private-request"))
	if err != nil || !again.Duplicate || len(sub.Events) != 0 {
		t.Fatal("idempotent retry produced a second memory")
	}
	cached := e.Snapshot()
	result.Life.Stories[0].Actors[0] = "edited"
	cached.Life.Residents[0].Bonds[0].Level = -10
	if !reflect.DeepEqual(e.Snapshot().Life, event.Life) {
		t.Fatal("exported life aliases the live cache")
	}
	restarted, err := New(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Shutdown()
	if !reflect.DeepEqual(restarted.Snapshot().Life, event.Life) {
		t.Fatal("restarting changed the world seed or the story")
	}

	for _, hide := range []bool{true, false} {
		if err := e.Hide(ctx, result.Flower.ID, hide); err != nil {
			t.Fatal(err)
		}
		data := <-sub.Events
		if strings.Contains(string(data), result.Flower.ID) == hide {
			t.Fatal("moderated flower or memories out of sync")
		}
		if !hide && !reflect.DeepEqual(e.Snapshot().Life, event.Life) {
			t.Fatal("restored flower changed the timeline")
		}
	}
	if err := e.BanFlower(ctx, result.Flower.ID); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(<-sub.Events), result.Flower.ID) {
		t.Fatal("banned flower remained in a memory")
	}
	if err := e.NewGarden(ctx); err != nil {
		t.Fatal(err)
	}
	var snap Snapshot
	if json.Unmarshal(<-sub.Events, &snap) != nil || snap.Garden.ID == 1 || snap.Garden.Revision != 0 ||
		snap.Life.Tick != 0 || len(snap.Flowers) != 0 || strings.Contains(snap.Life.Stories[0].ID, "1-") {
		t.Fatal("new garden did not get its own timeline")
	}
}

func TestLifeClockOnlyPushesOptedInAndNeverAdvancesRevision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := testWorld()
		g.born = time.Now().UTC()
		g.Revision = 27
		e := &Engine{state: Snapshot{Garden: g, Type: "snapshot", Flowers: []Flower{}}, subs: make(map[*Subscription]struct{})}
		legacy, observing := e.Subscribe(), e.SubscribeLife()
		<-legacy.Events
		<-observing.Events
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		go e.RunLife(ctx)
		synctest.Wait()
		time.Sleep(lifeStep - time.Nanosecond)
		synctest.Wait()
		if len(observing.Events) != 0 {
			t.Fatal("premature tick")
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		var event lifeEvent
		if len(observing.Events) != 1 || json.Unmarshal(<-observing.Events, &event) != nil ||
			event.Type != "life" || event.Revision != 27 || event.GardenID != g.ID || event.Life.Tick != 1 ||
			len(legacy.Events) != 0 || e.Snapshot().Garden.Revision != 27 {
			t.Fatal("life updates should not consume a revision or reach legacy clients")
		}
		stop()
		synctest.Wait()
		time.Sleep(lifeStep)
		synctest.Wait()
		if len(observing.Events) != 0 {
			t.Fatal("clock did not stop when context was canceled")
		}
	})
}

func TestRecipientCheckedAtPlantingTimeAndNotOnRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store, e, _ := setup(t)
		ctx := context.Background()
		sub := e.SubscribeLife()
		<-sub.Events
		req := sample("gift-at-boundary")
		req.X, req.Y, req.Recipient = 1200, 930, "tuan"
		// Start with a cached snapshot before the residents switch paths.
		time.Sleep(3*lifeStep - time.Nanosecond)
		if err := e.Snapshot().Garden.checkRecipient(req, time.Now()); err != nil {
			t.Fatal(err)
		}
		<-sub.Events
		time.Sleep(time.Nanosecond)
		if _, err := e.Plant(ctx, "visitor", req); err != ErrResidentMoved {
			t.Fatalf("expected the recipient to have moved, got %v", err)
		}
		state, _, err := store.load(ctx)
		if err != nil || state.Garden.Revision != 0 || len(state.Flowers) != 16 || len(sub.Events) != 0 {
			t.Fatal("a declined gift changed the garden")
		}

		req.Recipient = "momo"
		result, err := e.Plant(ctx, "visitor", req)
		if err != nil || result.Life.Stories[0].Actors[0] != req.Recipient ||
			result.Flower.CreatedAt != time.Now().UTC().Format(time.RFC3339Nano) {
			t.Fatalf("gift and reaction disagree: %+v, %v", result, err)
		}
		<-sub.Events
		time.Sleep(3 * lifeStep)
		retry, err := e.Plant(ctx, "visitor", req)
		if err != nil || !retry.Duplicate || retry.Flower != result.Flower || len(sub.Events) != 0 {
			t.Fatalf("retry rechecked a committed gift: %+v, %v", retry, err)
		}
	})
}

func TestExistingDatabaseCatchesUpAfterOfflineInterval(t *testing.T) {
	store, e, path := setup(t)
	ctx := context.Background()
	f, err := e.Plant(ctx, "private", sample("offline-test"))
	if err != nil {
		t.Fatal(err)
	}
	// Age an existing schema-v1 database by a whole number of garden days,
	// with a flower that started a story three turns before the restart.
	born := time.Now().UTC().Add(-24*time.Hour - 2*time.Second)
	if _, err := store.db.Exec("UPDATE gardens SET created_at=? WHERE active=1", born.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec("UPDATE flowers SET created_at=?", born.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	recent := born.Add(24*time.Hour - 3*lifeStep + time.Second)
	if _, err := store.db.Exec("UPDATE flowers SET created_at=? WHERE id=?", recent.Format(time.RFC3339Nano), f.Flower.ID); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	resumed, err := New(ctx, reopened)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Shutdown()
	got := resumed.Snapshot()
	if got.Garden.Revision != 1 || got.Garden.Planted != 17 || got.Life.Tick != daySteps*120 {
		t.Fatalf("unexpected restored state, garden=%+v tick=%d", got.Garden, got.Life.Tick)
	}
	for _, story := range got.Life.Stories[:4] {
		if story.FlowerID != f.Flower.ID {
			t.Fatalf("offline story lost its original flower: %+v", story)
		}
	}
}
