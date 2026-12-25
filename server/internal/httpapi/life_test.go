package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/ieuforu/little-garden/server/internal/garden"
)

func TestLifeFollowsTheSameAnonymousStreamAndAuthenticatedPlant(t *testing.T) {
	_, server := testServer(t)
	initial := httpCall(t, server, "GET", "/api/v1/garden", "", "", nil)
	var world garden.Snapshot
	if err := json.NewDecoder(initial.Body).Decode(&world); err != nil || world.Life == nil || len(world.Life.Stories) == 0 {
		t.Fatal("missing anonymous life snapshot")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/ws?life=1"
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {server.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	_, data, err := conn.Read(ctx)
	var snapshot garden.Snapshot
	if err != nil || json.Unmarshal(data, &snapshot) != nil || !reflect.DeepEqual(snapshot.Life, world.Life) {
		t.Fatal("garden and initial websocket snapshots disagree")
	}

	const plant = `{"gardenId":1,"requestId":"private-plant-request","x":1100,"y":950,"palette":2}`
	if response := httpCall(t, server, "POST", "/api/v1/flowers", plant, server.URL, nil); response.StatusCode != 401 {
		t.Fatal("observation must not grant planting rights")
	}
	response := httpCall(t, server, "POST", "/api/v1/flowers", plant, server.URL, testSession(t, server))
	var saved, event garden.PlantResult
	if response.StatusCode != 201 || json.NewDecoder(response.Body).Decode(&saved) != nil || saved.Life == nil {
		t.Fatal("missing inline resident reaction")
	}
	_, data, err = conn.Read(ctx)
	if err != nil || json.Unmarshal(data, &event) != nil || !reflect.DeepEqual(event, saved) ||
		event.Life.Stories[0].FlowerID != event.Flower.ID || strings.Contains(string(data), "private-plant-request") {
		t.Fatal("inconsistent or private stream data")
	}
}

func TestGiftUsesExistingSessionAndRejectsWrongRecipient(t *testing.T) {
	_, server := testServer(t)
	cookie := testSession(t, server)
	const prefix = `{"gardenId":1,"requestId":"gift-at-center","x":1200,"y":930,"palette":2,"recipient":"`
	for _, tc := range []struct {
		id     string
		status int
		code   string
	}{
		{"unknown", 400, "invalid_flower"},
		{"lu", 409, "resident_moved"},
		{"tuan", 201, ""},
	} {
		response := httpCall(t, server, "POST", "/api/v1/flowers", prefix+tc.id+`"}`, server.URL, cookie)
		var body struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil || response.StatusCode != tc.status || body.Error != tc.code {
			t.Fatalf("gift to %s: status %d, code %q, decode %v", tc.id, response.StatusCode, body.Error, err)
		}
	}
}
