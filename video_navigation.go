package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// VideoNeighbor is a previous or next video in the current folder.
type VideoNeighbor struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// VideoNeighbors describes the ordered sequence around the current video.
// Index is zero-based; Total is the number of videos in the folder.
type VideoNeighbors struct {
	Previous *VideoNeighbor `json:"previous"`
	Next     *VideoNeighbor `json:"next"`
	Index    int            `json:"index"`
	Total    int            `json:"total"`
}

type videoOrderEntry struct {
	Path      string
	Name      string
	HasNumber bool
	Number    int
	Created   time.Time
	Modified  time.Time
}

func leadingVideoNumber(name string) (int, bool) {
	trimmed := strings.TrimLeft(name, " \t")
	end := 0
	for end < len(trimmed) && trimmed[end] >= '0' && trimmed[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	number, err := strconv.Atoi(trimmed[:end])
	if err != nil {
		return 0, false
	}
	return number, true
}

func naturalVideoLess(a, b string) bool {
	aa := strings.ToLower(a)
	bb := strings.ToLower(b)
	i, j := 0, 0
	for i < len(aa) && j < len(bb) {
		if aa[i] >= '0' && aa[i] <= '9' && bb[j] >= '0' && bb[j] <= '9' {
			ei, ej := i, j
			for ei < len(aa) && aa[ei] >= '0' && aa[ei] <= '9' {
				ei++
			}
			for ej < len(bb) && bb[ej] >= '0' && bb[ej] <= '9' {
				ej++
			}
			na, _ := strconv.Atoi(aa[i:ei])
			nb, _ := strconv.Atoi(bb[j:ej])
			if na != nb {
				return na < nb
			}
			i, j = ei, ej
			continue
		}
		if aa[i] != bb[j] {
			return aa[i] < bb[j]
		}
		i++
		j++
	}
	return len(aa) < len(bb)
}

func sortVideoEntries(entries []videoOrderEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.HasNumber != b.HasNumber {
			return a.HasNumber
		}
		if a.HasNumber && a.Number != b.Number {
			return a.Number < b.Number
		}
		if !a.HasNumber {
			at := a.Created
			bt := b.Created
			if at.IsZero() {
				at = a.Modified
			}
			if bt.IsZero() {
				bt = b.Modified
			}
			if !at.Equal(bt) && !at.IsZero() && !bt.IsZero() {
				return at.Before(bt)
			}
			if !a.Modified.Equal(b.Modified) {
				return a.Modified.Before(b.Modified)
			}
		}
		return naturalVideoLess(a.Name, b.Name)
	})
}

func fileCreationTime(info os.FileInfo) time.Time {
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}

// GetVideoNeighbors returns the previous and next video in the same folder.
// Numbered filenames come first in numeric order; unnumbered videos follow in
// creation-time order (oldest first).
func (a *App) GetVideoNeighbors(path string) (VideoNeighbors, error) {
	path = absClean(path)
	a.mu.RLock()
	root := a.state.Workspace
	a.mu.RUnlock()
	if !insideRootResolved(root, path) {
		return VideoNeighbors{}, fmt.Errorf("el video está fuera del espacio de trabajo")
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || !isVideo(path) {
		return VideoNeighbors{}, fmt.Errorf("el video no existe")
	}
	parent := filepath.Dir(path)
	if !insideRootResolved(root, parent) {
		return VideoNeighbors{}, fmt.Errorf("la carpeta del video está fuera del espacio de trabajo")
	}
	dirEntries, err := os.ReadDir(parent)
	if err != nil {
		return VideoNeighbors{}, err
	}
	entries := make([]videoOrderEntry, 0, len(dirEntries))
	for _, entry := range dirEntries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		full := filepath.Join(parent, entry.Name())
		if !isVideo(full) {
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil {
			continue
		}
		number, hasNumber := leadingVideoNumber(entry.Name())
		entries = append(entries, videoOrderEntry{
			Path:      full,
			Name:      entry.Name(),
			HasNumber: hasNumber,
			Number:    number,
			Created:   fileCreationTime(fileInfo),
			Modified:  fileInfo.ModTime(),
		})
	}
	sortVideoEntries(entries)
	current := -1
	for i, entry := range entries {
		if samePath(entry.Path, path) {
			current = i
			break
		}
	}
	if current < 0 {
		return VideoNeighbors{}, fmt.Errorf("el video no está en la secuencia")
	}
	out := VideoNeighbors{Index: current, Total: len(entries)}
	if current > 0 {
		out.Previous = &VideoNeighbor{Path: entries[current-1].Path, Name: entries[current-1].Name}
	}
	if current+1 < len(entries) {
		out.Next = &VideoNeighbor{Path: entries[current+1].Path, Name: entries[current+1].Name}
	}
	return out, nil
}
