//go:build darwin

package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
)

// The packaged app can post under its own Notification Center identity without
// opening a window. Keep the AppleScript banner for CLI-only installations.
type desktopChannel struct {
	executable func(context.Context) (string, error)
}

func newDesktopChannel() channel { return &desktopChannel{executable: notificationExecutable} }

func (d *desktopChannel) name() string { return ChannelDesktop }

func (d *desktopChannel) send(ctx context.Context, n Note) error {
	path, err := d.executable(ctx)
	if err != nil {
		return err
	}
	if path == "" {
		return osascriptRun(ctx, osascriptArgv(n))
	}
	payload, err := json.Marshal(n)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// The first banner may need a human to answer macOS's permission prompt.
	// The helper bounds that wait itself; the daemon can finish its fan-out now.
	cmd := exec.Command(path, DesktopNotificationArg)
	cmd.Stdin = bytes.NewReader(payload)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// Ask Launch Services for the bundle, preferring the running copy (including
// wails3 dev). The capability key keeps an older Lola from opening its normal
// window once per banner. This lookup never launches the app or posts a note.
func notificationExecutable(ctx context.Context) (string, error) {
	const lookup = `ObjC.import('AppKit');
function run() {
  const id = 'dev.sushi.lola.desktop';
  const running = $.NSRunningApplication.runningApplicationsWithBundleIdentifier(id);
  const url = Number(running.count) > 0 ? running.firstObject.bundleURL : $.NSWorkspace.sharedWorkspace.URLForApplicationWithBundleIdentifier(id);
  if (url.isNil()) return '';
  const bundle = $.NSBundle.bundleWithURL(url);
  return ObjC.unwrap(bundle.objectForInfoDictionaryKey('LolaSessionNotifications')) ? bundle.executablePath.js : '';
}`
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", lookup).Output()
	return strings.TrimSpace(string(out)), err
}

// osascriptArgv builds the full argv for the notification. A short subtitle
// identifies the session; URLs stay in link-capable channels such as Slack.
// All interpolated strings are escaped as AppleScript literals.
func osascriptArgv(n Note) []string {
	script := `display notification "` + escapeAppleScript(n.Body) +
		`" with title "` + escapeAppleScript(n.Title) + `"`
	if n.Subtitle != "" {
		script += ` subtitle "` + escapeAppleScript(n.Subtitle) + `"`
	}
	return []string{"/usr/bin/osascript", "-e", script}
}

// escapeAppleScript renders s safe to embed inside an AppleScript double-quoted
// string literal: backslash and quote are escaped, and control characters that
// would otherwise be a syntax error (a literal newline cannot span an
// AppleScript string) become their escape sequences.
func escapeAppleScript(s string) string {
	return strings.NewReplacer(
		"\\", "\\\\",
		"\"", "\\\"",
		"\n", "\\n",
		"\r", "\\r",
		"\t", "\\t",
	).Replace(s)
}

// osascriptRun is the exec seam. Tests override it to capture the argv without
// invoking osascript(1). osascript's own output is discarded.
var osascriptRun = func(ctx context.Context, argv []string) error {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}
