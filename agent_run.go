package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// agentLogMaxSize is the size of agent.log that starts a new file.
const agentLogMaxSize = 1 << 20

const macOSNoticeMinInterval = 3 * time.Second

// commandAgent is the start point of the notice agent. A LaunchAgent starts it at each login, as the user.
// It reads state.json every 2 seconds and shows the notices. With --show, it shows the tray icon again and stops.
func commandAgent(paths appPaths, args []string) error {
	flags := newFlagSet("agent")
	isShow := flags.Bool("show", false, text(msgFlagAgentShow))
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *isShow {
		if runtime.GOOS == "linux" {
			_, err := runCommand("systemctl", "--user", "start", trayUnit)
			return err
		}
		_, err := runCommand("launchctl", "kickstart", "gui/"+strconv.Itoa(os.Getuid())+"/"+trayLabel)
		return err
	}
	userDir, err := getUserAppDir()
	if err != nil {
		return err
	}
	runNoticeAgent(context.Background(), paths.State, userDir, showNotice)
	return nil
}

func runNoticeAgent(ctx context.Context, statePath, userDir string, send func(string) error) {
	settingsPath := filepath.Join(userDir, "agent.json")
	logPath := filepath.Join(userDir, "agent.log")
	settings, isFirstRun := loadAgentSettings(settingsPath)
	model := newAgentModel(settings)
	logAgent(logPath, "start, version %s, process %d, first run: %v", version, os.Getpid(), isFirstRun)
	// The watch gives a notice soon after each save of the service. The poll every 2 seconds is the backup.
	changes := watchFiles(ctx, statePath)
	isSettingsSaved := false
	for {
		// The tray changes agent.json, so the agent reads it again at each pass.
		settings, _ = loadAgentSettings(settingsPath)
		model.settings = settings
		state := readServiceState(statePath)
		notices := model.update(time.Now(), state, isFirstRun)
		changesBeforePoll := changes
		pollDelay := agentInterval
		if runtime.GOOS == "darwin" && len(notices) > 0 {
			// Collect changes during the minimum banner interval in the next read.
			lines := make([]string, len(notices))
			for i, next := range notices {
				lines[i] = next.Text
			}
			notices = []notice{{Text: strings.Join(lines, "\n")}}
			changesBeforePoll = nil
			pollDelay = macOSNoticeMinInterval
		}
		for _, next := range notices {
			err := send(next.Text)
			logAgent(logPath, "notice %q, error: %v", next.Text, err)
		}
		// The model shows the start notices only with a state. So the agent saves the first run and the version
		// only after such a pass, and only 1 time, so that a failed save does not fill the log.
		if state != nil && !isSettingsSaved && (isFirstRun || settings.Version != version) {
			isFirstRun, isSettingsSaved = false, true
			settings.Version = version
			if err := saveAgentSettings(settingsPath, settings); err != nil {
				logAgent(logPath, "cannot save %s: %v", settingsPath, err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-changesBeforePoll:
		case <-time.After(pollDelay):
		}
	}
}

// logAgent writes 1 line to agent.log in the folder of the user.
func logAgent(path, format string, args ...any) {
	line := time.Now().Format(debugTimeFormat) + " " + cleanLogText(fmt.Sprintf(format, args...))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		_ = appendLogLimit(path, []string{line}, agentLogMaxSize)
	}
}
