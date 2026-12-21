package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/patriceckhart/zot/packages/agent/ext"
	"github.com/stretchr/testify/assert"
)

func TestShouldNotify(t *testing.T) {
	tests := []struct {
		name  string
		event ext.Event
		want  bool
	}{
		{name: "confirmation requested", event: ext.Event{Name: "tool_confirmation_requested"}, want: true},
		{name: "final reply", event: ext.Event{Name: "turn_end", Stop: "end"}, want: true},
		{name: "intermediate tool turn", event: ext.Event{Name: "turn_end", Stop: "tool_use"}, want: false},
		{name: "aborted turn", event: ext.Event{Name: "turn_end", Stop: "aborted"}, want: false},
		{name: "ordinary tool call", event: ext.Event{Name: "tool_call"}, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shouldNotify(test.event); got != test.want {
				t.Fatalf("shouldNotify(%+v) = %v, want %v", test.event, got, test.want)
			}
		})
	}
}

func TestLinuxPlayerCmd(t *testing.T) {
	orig := lookPath
	t.Cleanup(func() { lookPath = orig })

	sp := "ding.mp3"
	tmpDir := t.TempDir()

	players := []string{"gst-launch-1.0", "pw-play", "paplay", "ffplay", "cvlc", "mpg123"}

	for _, player := range players {
		t.Run(player, func(t *testing.T) {
			fakePlayer := filepath.Join(tmpDir, player)
			if err := os.WriteFile(fakePlayer, []byte("#!/bin/sh\n"), 0755); err != nil {
				t.Fatal(err)
			}

			lookPath = func(file string) (string, error) {
				return fakePlayer, nil
			}

			cmd, err := linuxPlayerCmd(sp)
			assert.NotNil(t, cmd)
			assert.Nil(t, err)
		})
	}

	lookPath = func(file string) (string, error) {
		return "", exec.ErrNotFound
	}

	cmd, err := linuxPlayerCmd(sp)
	assert.Nil(t, cmd)
	assert.NotNil(t, err)
}
