package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSortVideoEntriesByNumber(t *testing.T) {
	entries := []videoOrderEntry{
		{Name: "10. diez.mp4", HasNumber: true, Number: 10},
		{Name: "02. dos.mp4", HasNumber: true, Number: 2},
		{Name: "01. uno.mp4", HasNumber: true, Number: 1},
	}
	sortVideoEntries(entries)
	want := []string{"01. uno.mp4", "02. dos.mp4", "10. diez.mp4"}
	for i, name := range want {
		if entries[i].Name != name {
			t.Fatalf("position %d: got %s, want %s", i, entries[i].Name, name)
		}
	}
}

func TestSortVideoEntriesByDateAndNumbersFirst(t *testing.T) {
	now := time.Now()
	entries := []videoOrderEntry{
		{Name: "sin fecha reciente.mp4", Created: now.Add(2 * time.Hour), Modified: now},
		{Name: "sin fecha antigua.mp4", Created: now.Add(-2 * time.Hour), Modified: now},
		{Name: "01. numerado.mp4", HasNumber: true, Number: 1},
	}
	sortVideoEntries(entries)
	if entries[0].Name != "01. numerado.mp4" {
		t.Fatalf("numbered video should be first: %s", entries[0].Name)
	}
	if entries[1].Name != "sin fecha antigua.mp4" || entries[2].Name != "sin fecha reciente.mp4" {
		t.Fatalf("unnumbered videos should be oldest first: %v", entries)
	}
}

func TestGetVideoNeighbors(t *testing.T) {
	app := newFeatureTestApp(t)
	root := app.state.Workspace
	for _, name := range []string{"01. uno.mp4", "02. dos.mp4", "03. tres.mp4"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("video"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	neighbors, err := app.GetVideoNeighbors(filepath.Join(root, "02. dos.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	if neighbors.Index != 1 || neighbors.Total != 3 {
		t.Fatalf("unexpected position: %+v", neighbors)
	}
	if neighbors.Previous == nil || neighbors.Previous.Name != "01. uno.mp4" {
		t.Fatalf("unexpected previous: %+v", neighbors.Previous)
	}
	if neighbors.Next == nil || neighbors.Next.Name != "03. tres.mp4" {
		t.Fatalf("unexpected next: %+v", neighbors.Next)
	}
	first, err := app.GetVideoNeighbors(filepath.Join(root, "01. uno.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Previous != nil || first.Next == nil {
		t.Fatalf("unexpected first boundaries: %+v", first)
	}
	if _, err := app.GetVideoNeighbors(filepath.Join(os.TempDir(), "outside.mp4")); err == nil {
		t.Fatal("expected outside path to be rejected")
	}
}
