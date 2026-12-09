package platform

// import (
// 	"context"
// 	"encoding/json"
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"
// )

// func TestTelegramLocationSenderSendsMessageAndLiveLocation(t *testing.T) {
// 	type request struct {
// 		method  string
// 		chatID  string
// 		text    string
// 		lat     float64
// 		lon     float64
// 		liveFor int
// 	}
// 	var requests []request

// 	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		var payload struct {
// 			ChatID     string  `json:"chat_id"`
// 			Text       string  `json:"text"`
// 			Latitude   float64 `json:"latitude"`
// 			Longitude  float64 `json:"longitude"`
// 			LivePeriod int     `json:"live_period"`
// 		}
// 		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
// 			t.Errorf("decode request: %v", err)
// 		}
// 		requests = append(requests, request{
// 			method:  r.URL.Path,
// 			chatID:  payload.ChatID,
// 			text:    payload.Text,
// 			lat:     payload.Latitude,
// 			lon:     payload.Longitude,
// 			liveFor: payload.LivePeriod,
// 		})
// 		w.Header().Set("Content-Type", "application/json")
// 		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":17}}`))
// 	}))
// 	defer server.Close()

// 	telegram := &Telegram{api: server.URL, client: server.Client()}
// 	sender, err := NewTelegramLocationSender(telegram, func(_ context.Context, vehicleID string) (string, error) {
// 		if vehicleID != "vehicle-123" {
// 			t.Fatalf("resolved vehicle ID = %q, want vehicle-123", vehicleID)
// 		}
// 		return "-100987654", nil
// 	})
// 	if err != nil {
// 		t.Fatalf("create Telegram location sender: %v", err)
// 	}

// 	err = sender.SendVehicleLocation(context.Background(), "vehicle-123", 9.02, 38.75, "Vehicle is moving")
// 	if err != nil {
// 		t.Fatalf("send vehicle location: %v", err)
// 	}
// 	if len(requests) != 2 {
// 		t.Fatalf("Telegram requests = %d, want 2", len(requests))
// 	}
// 	if got := requests[0]; got.method != "/sendMessage" || got.chatID != "-100987654" || got.text != "Vehicle is moving" {
// 		t.Errorf("message request = %+v", got)
// 	}
// 	if got := requests[1]; got.method != "/sendLocation" || got.chatID != "-100987654" || got.lat != 9.02 || got.lon != 38.75 || got.liveFor != 86400 {
// 		t.Errorf("location request = %+v", got)
// 	}
// }
