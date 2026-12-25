package garden

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// A garden day is twelve minutes. Replay covers a day of memories, plus the
// preceding half-day of encounters that can influence the next conversation.
// It costs the same after a year offline as it does after an afternoon.
const (
	lifeStep    = 30 * time.Second
	daySteps    = 24
	bondWindow  = daySteps / 2
	storyLimit  = 8
	memoryLimit = 4
)

type GardenLife struct {
	Tick      int64       `json:"tick"`
	Phase     string      `json:"phase"`
	NextAt    string      `json:"nextAt"`
	Residents [3]Resident `json:"residents"`
	Stories   []Story     `json:"stories"`
}

type Resident struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Role     string  `json:"role"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Place    string  `json:"place"`
	Thought  string  `json:"thought"`
	Memories []Story `json:"memories"`
	Bonds    []Bond  `json:"bonds"`
}

type Bond struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
}

type Story struct {
	ID       string   `json:"id"`
	At       string   `json:"at"`
	Text     string   `json:"text"`
	Actors   []string `json:"actors"`
	FlowerID string   `json:"flowerId,omitempty"`
}

const (
	momo = iota
	tuan
	lu
)

var neighbors = [...]struct {
	id, name, role string
	thoughts       [4]string
}{
	{"momo", "桃桃", "花朵画师", [4]string{"露珠能当放大镜吗？", "再多画一瓣就好。", "把晚霞留在画纸上。", "给月亮描一条银边。"}},
	{"tuan", "团子", "点心师", [4]string{"面团也打了个哈欠。", "刚出炉的要分着吃。", "还够烤一盘小月亮。", "等酵母做完这个梦。"}},
	{"lu", "小露", "送信员", [4]string{"今天的第一封信给谁？", "顺着花香就不会迷路。", "赶在日落前送到吧。", "嘘，信箱睡着了。"}},
}

var colors = [...]string{"珊瑚橘", "雾紫", "麦芽黄", "晴蓝"}
var favorites = [...]int{momo, momo, tuan, lu}

func phaseAt(tick int64) int {
	switch h := tick % daySteps; {
	case h < 6:
		return 0
	case h < 14:
		return 1
	case h < 18:
		return 2
	default:
		return 3
	}
}

func area(x, y float64) string {
	zone := 0
	if x >= 1350 {
		zone = 2
	} else if x >= 1050 {
		zone = 1
	}
	if y < 760 {
		return [...]string{"露珠坡", "向阳地", "风铃坡"}[zone]
	}
	return [...]string{"西边花径", "花园中央", "晚风坡"}[zone]
}

// SplitMix64 gives each decision its own repeatable draw. No mutable PRNG
// stream means skipping older days never changes a newer day's results.
func mix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

type bloom struct {
	flower Flower
	at     time.Time
	tick   int64
	owner  int
}

type village struct {
	garden Garden
	seed   uint64
	life   GardenLife
	// Each cell holds the two residents who shared a moment at that step.
	meetings [bondWindow][2]int
}

func newVillage(g Garden) *village {
	return &village{garden: g, seed: mix(uint64(g.born.UnixNano()) ^ uint64(g.ID))}
}

func (g Garden) tick(t time.Time) int64 {
	return max(0, int64(t.Sub(g.born)/lifeStep))
}

func (v *village) position(who int, tick int64) (float64, float64) {
	// The three paths stay in view together at the initial mobile scale.
	// They swap sides after a few turns, never occupying the same spot.
	lane := (who + int(tick/3%3)) % 3
	jitter := mix(v.seed + uint64(tick)*3 + uint64(who))
	x := 840 + lane*360 + int(jitter%101) - 50
	y := [...]int{610, 930, 710}[(lane+phaseAt(tick))%3] + int((jitter>>16)%141) - 70
	return float64(x), float64(y)
}

// The request precondition and replay must agree even at a tick boundary.
func (v *village) nearest(x, y float64, tick int64) int {
	owner, best := 0, math.Inf(1)
	for i := range neighbors {
		rx, ry := v.position(i, tick)
		if d := math.Hypot(x-rx, y-ry); d < best {
			owner, best = i, d
		}
	}
	return owner
}

func (g Garden) checkRecipient(req PlantRequest, at time.Time) error {
	if req.Recipient == "" {
		return nil
	}
	for i, n := range neighbors {
		if n.id == req.Recipient {
			if newVillage(g).nearest(req.X, req.Y, g.tick(at)) != i {
				return ErrResidentMoved
			}
			return nil
		}
	}
	return ErrInvalid
}

func (v *village) flowers(flowers []Flower, now time.Time) []bloom {
	out := make([]bloom, 0, len(flowers))
	for _, f := range flowers {
		at, err := time.Parse(time.RFC3339Nano, f.CreatedAt)
		if err != nil || f.GardenID != v.garden.ID || at.After(now) || f.Palette < 0 || f.Palette >= len(colors) {
			continue
		}
		b := bloom{flower: f, at: at, tick: v.garden.tick(at), owner: -1}
		// Starter flowers are scenery from the start, not visitor activity.
		if !strings.HasPrefix(f.ID, "starter-") {
			b.owner = v.nearest(f.X, f.Y, b.tick)
		}
		out = append(out, b)
	}
	// Moderation restores may append an older flower to the in-memory list.
	slices.SortFunc(out, func(a, b bloom) int {
		if d := a.at.Compare(b.at); d != 0 {
			return d
		}
		return strings.Compare(a.flower.ID, b.flower.ID)
	})
	return out
}

// The favorite color, walking distance and a little curiosity all matter.
func (v *village) choose(flowers []bloom, who int, tick int64, seed uint64) *bloom {
	x, y := v.position(who, tick)
	var chosen *bloom
	best := math.Inf(-1)
	for i := range flowers {
		b := &flowers[i]
		if b.tick >= tick {
			break
		}
		f := b.flower
		score := float64(mix(seed^uint64(f.Seed))%900) - math.Hypot(x-f.X, y-f.Y)
		if favorites[f.Palette] == who {
			score += 320
		}
		if score > best {
			best, chosen = score, b
		}
	}
	return chosen
}

func (v *village) bond(a, b int) int {
	n := 1
	for _, pair := range v.meetings {
		if pair == [2]int{a, b} || pair == [2]int{b, a} {
			n++
		}
	}
	return min(n, 5)
}

func (v *village) remember(key string, at time.Time, text, thought string, flower *bloom, actors ...int) {
	s := Story{
		ID: fmt.Sprintf("%d-%s", v.garden.ID, key), At: at.UTC().Format(time.RFC3339Nano),
		Text: text, Actors: make([]string, len(actors)),
	}
	if flower != nil {
		s.FlowerID = flower.flower.ID
	}
	for i, actor := range actors {
		s.Actors[i] = neighbors[actor].id
	}
	for _, actor := range actors {
		r := &v.life.Residents[actor]
		r.Memories = prependStory(r.Memories, s, memoryLimit)
	}
	if v.garden.tick(at) == v.life.Tick {
		v.life.Residents[actors[0]].Thought = thought
	}
	v.life.Stories = prependStory(v.life.Stories, s, storyLimit)
}

func prependStory(entries []Story, story Story, limit int) []Story {
	if len(entries) < limit {
		entries = append(entries, Story{})
	}
	copy(entries[1:], entries)
	entries[0] = story
	return entries
}

// lifeAt is a pure projection of the current garden's visible flowers and its
// persisted creation time. Neither private session data nor a new table is used.
func lifeAt(g Garden, flowers []Flower, now time.Time) *GardenLife {
	tick := g.tick(now)
	phase := phaseAt(tick)
	v := newVillage(g)
	v.life.Tick = tick
	v.life.NextAt = g.born.Add(time.Duration(tick+1) * lifeStep).UTC().Format(time.RFC3339Nano)
	v.life.Phase = [...]string{"morning", "day", "dusk", "night"}[phase]
	for i, n := range neighbors {
		x, y := v.position(i, tick)
		v.life.Residents[i] = Resident{
			ID: n.id, Name: n.name, Role: n.role, X: x, Y: y,
			Place: area(x, y), Thought: n.thoughts[phase], Memories: []Story{},
		}
	}
	plants := v.flowers(flowers, now)
	start := max(0, tick-daySteps-bondWindow)
	var latest *bloom
	i := 0
	for i < len(plants) && plants[i].tick < start {
		if plants[i].owner >= 0 {
			latest = &plants[i]
		}
		i++
	}
	for step := start; step <= tick; step++ {
		v.meetings[step%bondWindow] = [2]int{}
		v.turn(step, plants, latest)
		for i < len(plants) && plants[i].tick == step {
			if plants[i].owner >= 0 {
				latest = &plants[i]
				v.notice(latest)
			}
			i++
		}
	}
	for i := range neighbors {
		r := &v.life.Residents[i]
		for j, n := range neighbors {
			if i != j {
				r.Bonds = append(r.Bonds, Bond{n.id, v.bond(i, j)})
			}
		}
	}
	return &v.life
}
