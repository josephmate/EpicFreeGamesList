package main

import "testing"

func TestGetRealSandboxIDUsesProductNamespace(t *testing.T) {
	element := GameEntry{
		Namespace: "d5241c76f178492ea1540fce45616757",
	}
	element.KeyImages = append(element.KeyImages, struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}{
		URL: "https://cdn1.epicgames.com/df37f065c3f14eadbf011177396e2966/offer/EGS_AlienIsolation.jpg",
	})

	got := getRealSandboxID(element)
	if got != "df37f065c3f14eadbf011177396e2966" {
		t.Fatalf("getRealSandboxID() = %q, want real product namespace", got)
	}
}
