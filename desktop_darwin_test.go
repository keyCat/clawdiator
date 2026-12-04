package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAgentMacOSNoticeBatches(t *testing.T) {
	useLanguage(t, languageEnglish)
	statePath := filepath.Join(t.TempDir(), "state.json")
	state := &serviceState{Country: "DE", Pause: pauseState{IsOn: true}}
	if err := saveServiceState(statePath, state); err != nil {
		t.Fatal(err)
	}
	type banner struct {
		message string
		at      time.Time
	}
	banners := make(chan banner, 3)
	done := make(chan struct{})
	userDir := t.TempDir()
	go func() {
		defer close(done)
		runNoticeAgent(t.Context(), statePath, userDir, func(message string) error {
			banners <- banner{message, time.Now()}
			return nil
		})
	}()
	t.Cleanup(func() { <-done })
	next := func() banner {
		t.Helper()
		select {
		case b := <-banners:
			return b
		case <-time.After(5 * time.Second):
			t.Fatal("the agent did not send a banner")
			return banner{}
		}
	}
	first := next()
	if first.message != "clawdiator works. Country: DE.\nThe block is paused with no end." {
		t.Fatalf("the first-run and pause notices must share a banner: %q", first.message)
	}

	// A second save can arrive as soon as the first banner is sent.
	newCore(state, nil).addError(time.Now(), "disk full")
	if err := saveServiceState(statePath, state); err != nil {
		t.Fatal(err)
	}
	second := next()
	if second.message != text(msgNoticeServiceError, "disk full") || second.at.Sub(first.at) < 3*time.Second {
		t.Errorf("the next banner must arrive at least three seconds later: %q after %v", second.message, second.at.Sub(first.at))
	}
}

func TestShowNoticeTimeout(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "osascript"), []byte("#!/bin/sh\nexec /bin/sleep 10\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if err := showNotice("test"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a stuck osascript must give a timeout: %v", err)
	}
}

// TestBuildTerminalScript checks that a closed Terminal runs the command in its first window, so only 1 window opens.
// An open Terminal gets a new window for the command.
func TestBuildTerminalScript(t *testing.T) {
	script := buildTerminalScript(`sudo '/Library/Application Support/clawdiator/bin/clawdiator' update`)
	for _, want := range []string{
		`set wasRunning to application "Terminal" is running`,
		"if wasRunning then\n\t\tdo script \"sudo '/Library/Application Support/clawdiator/bin/clawdiator' update\"\n",
		`do script "sudo '/Library/Application Support/clawdiator/bin/clawdiator' update" in window 1`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the script has no %q:\n%s", want, script)
		}
	}
}
