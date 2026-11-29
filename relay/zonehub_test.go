package main

import "testing"

func TestDirectOnlyForTheAsker(t *testing.T) {
	hub := newZoneHub()
	hub.setMode("J1", "J2", "direct")
	hub.setMode("J2", "J1", "lot")
	hub.push("J2", []string{"bloc-de-j2"})
	hub.push("J1", []string{"bloc-de-j1"})
	if got := hub.take("J1", 0); got != "bloc-de-j2" {
		t.Fatalf("J1 doit recevoir J2 en direct, recu %q", got)
	}
	if got := hub.take("J2", 0); got != "" {
		t.Fatalf("J2 a demande le lot, recu %q", got)
	}
	if len(hub.listeners("J2")) != 1 || hub.listeners("J2")[0] != "J1" {
		t.Fatalf("seul J1 ecoute J2 en direct")
	}
}
