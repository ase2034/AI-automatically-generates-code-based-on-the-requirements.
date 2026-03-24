package api

import "testing"

func TestHubSubscribeAndBroadcast(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe("project-1")
	defer hub.Unsubscribe("project-1", ch)

	go hub.Broadcast("project-1", WSMessage{
		StepName:  "analyze",
		EventType: "start",
	})

	msg := <-ch
	if msg.StepName != "analyze" {
		t.Errorf("expected analyze, got %s", msg.StepName)
	}
}

func TestHubBroadcastNoSubscribers(t *testing.T) {
	hub := NewHub()
	hub.Broadcast("no-one", WSMessage{StepName: "test"})
}
