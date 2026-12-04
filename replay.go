package main

import (
	"errors"
	"regexp"
	"strings"
)

type ReplaySegment struct {
	Index     int    `json:"index"`
	Total     int    `json:"total"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp,omitempty"`
	Speaker   string `json:"speaker,omitempty"`
}
type ReplayState struct {
	Active  bool `json:"active"`
	Total   int  `json:"total"`
	Next    int  `json:"next"`
	Pending bool `json:"pending"`
}
type replaySession struct {
	Segments []ReplaySegment
	Cursor   int
	Pending  bool
}

func (r replaySession) state() ReplayState {
	return ReplayState{Active: len(r.Segments) > 0, Total: len(r.Segments), Next: r.Cursor + 1, Pending: r.Pending}
}

var replayTimestamp = regexp.MustCompile(`^\[?((?:\d{1,2}:){1,2}\d{2}|\d{4}-\d{2}-\d{2}[T ][0-9:.Z+-]+)\]?\s*[-–]?\s*(.*)$`)
var replaySpeaker = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9 ._-]{0,39}):\s*(.*)$`)

func parseReplay(text string) []ReplaySegment {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var result []ReplaySegment
	var current ReplaySegment
	flush := func() {
		if strings.TrimSpace(current.Text) != "" {
			current.Text = strings.TrimSpace(current.Text)
			result = append(result, current)
		}
		current = ReplaySegment{}
	}
	anyTimestamp := false
	for _, line := range lines {
		if replayTimestamp.MatchString(strings.TrimSpace(line)) {
			anyTimestamp = true
			break
		}
	}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			if !anyTimestamp {
				flush()
			}
			continue
		}
		if match := replayTimestamp.FindStringSubmatch(line); match != nil {
			flush()
			current.Timestamp = match[1]
			line = match[2]
		} else if !anyTimestamp {
			flush()
		}
		if match := replaySpeaker.FindStringSubmatch(line); match != nil && current.Text == "" {
			current.Speaker = match[1]
			line = match[2]
		}
		if current.Text != "" {
			current.Text += "\n"
		}
		current.Text += line
	}
	flush()
	for i := range result {
		result[i].Index = i + 1
		result[i].Total = len(result)
	}
	return result
}

func (a *App) LoadReplayTranscript(value string) (ReplayState, error) {
	if len(value) > 2*1024*1024 {
		return ReplayState{}, errors.New("transcript exceeds 2 MiB")
	}
	segments := parseReplay(value)
	if len(segments) == 0 {
		return ReplayState{}, errors.New("transcript is empty")
	}
	if len(segments) > 5000 {
		return ReplayState{}, errors.New("transcript exceeds 5000 segments")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.incident != nil {
		return ReplayState{}, errors.New("end the active incident before loading a replay")
	}
	a.replay = replaySession{Segments: segments}
	a.transcript = ""
	return a.replay.state(), nil
}

func (a *App) GetReplayState() ReplayState { a.mu.Lock(); defer a.mu.Unlock(); return a.replay.state() }

func (a *App) NextReplaySegment() (ReplaySegment, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.replay.state().Active {
		return ReplaySegment{}, errors.New("load a transcript for replay first")
	}
	if a.replay.Pending || a.transcript != "" {
		return ReplaySegment{}, errors.New("send the pending transcript evidence before advancing")
	}
	if a.replay.Cursor >= len(a.replay.Segments) {
		return ReplaySegment{}, errors.New("replay is complete")
	}
	segment := a.replay.Segments[a.replay.Cursor]
	a.replay.Cursor++
	a.replay.Pending = true
	prefix := ""
	if segment.Timestamp != "" {
		prefix = "[" + segment.Timestamp + "] "
	}
	if segment.Speaker != "" {
		prefix += segment.Speaker + ": "
	}
	a.transcript = prefix + segment.Text
	return segment, nil
}

func (a *App) StopReplay() { a.mu.Lock(); a.replay = replaySession{}; a.transcript = ""; a.mu.Unlock() }
