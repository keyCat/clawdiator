package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// showNotice shows a notice in the Notification Center. The notice comes from Script Editor,
// because osascript shows it. A stuck osascript must not stop the agent from reading new state.
func showNotice(message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	script := "display notification " + quoteAppleScript(message) + " with title " + quoteAppleScript(appName)
	err := exec.CommandContext(ctx, "osascript", "-e", script).Run()
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// runAsAdministrator runs the command as root after the password window of macOS.
// SUDO_USER gives the name of the user to the command, so that the log shows who started a pause.
func runAsAdministrator(user string, command ...string) error {
	var quoted []string
	for _, part := range command {
		quoted = append(quoted, quoteShell(part))
	}
	shell := "SUDO_USER=" + quoteShell(user) + " " + strings.Join(quoted, " ")
	script := "do shell script " + quoteAppleScript(shell) + " with administrator privileges"
	return exec.Command("osascript", "-e", script).Run()
}

// openTerminal opens a Terminal window that runs the command.
func openTerminal(command string) error {
	return exec.Command("osascript", "-e", buildTerminalScript(command)).Run()
}

// buildTerminalScript returns the AppleScript of openTerminal. A start of Terminal opens an empty window,
// and "do script" opens 1 more window. So a closed Terminal runs the command in its first window.
// An open Terminal gets a new window, so the command does not go into a window that the user works in.
func buildTerminalScript(command string) string {
	quoted := quoteAppleScript(command)
	return `set wasRunning to application "Terminal" is running
tell application "Terminal"
	if wasRunning then
		do script ` + quoted + `
	else
		reopen
		repeat 50 times
			if (count of windows) > 0 then exit repeat
			delay 0.1
		end repeat
		do script ` + quoted + ` in window 1
	end if
	activate
end tell`
}

// openLogFile opens the log in the Console app.
func openLogFile(path string) error {
	return exec.Command("open", "-a", "Console", path).Run()
}

// openURL opens the address in the default browser.
func openURL(url string) error {
	return exec.Command("open", url).Run()
}
