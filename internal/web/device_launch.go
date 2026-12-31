package web

import (
	"os"
	"regexp"
	"strings"
)

var installAPK = regexp.MustCompile("^" + adbCommand + `install (?:-r )?([\w./-]+\.apk)$`)

// A model may rebuild and test the APK in the same batch. Match only
// the plain debug task, never an arbitrary shell prefix or Gradle target.
var debugBuild = regexp.MustCompile(`^(?:export PATH="(?:/[\w./-]+:)+\$PATH";[ \t]*)?(?:gradle|\./gradlew) (?:(?:--offline|--no-daemon|--max-workers=\d+) )*(?::?[\w-]+:)?assembleDebug$`)

// Require an existing project APK and the same literal emulator on all
// steps. Parsing a command never selects a device or launches a process.
func (v *visualProgress) installTail(command string) (steps, pkg string) {
	if !strings.Contains(command, " install ") {
		return "", ""
	}
	first, rest, ok := strings.Cut(command, "&&")
	if ok && debugBuild.MatchString(strings.TrimSpace(first)) {
		command = rest
		first, rest, ok = strings.Cut(command, "&&")
	}
	if !ok || !strings.Contains(first, " install ") {
		return "", ""
	}
	first = strings.TrimSpace(first)
	install := installAPK.FindStringSubmatch(first)
	if len(install) != 2 || !emulatorSerial.MatchString(adbPrefix.FindString(first)) || !sameDevice(strings.Split(command, "&&")) {
		return "", ""
	}
	stop, _, _ := strings.Cut(rest, "&&")
	match := adbForceStop.FindStringSubmatch(strings.TrimSpace(stop))
	if len(match) != 2 || !v.builtAPK(install[1]) {
		return "", ""
	}
	return rest, match[1]
}

// An explicitly requested capture after installing a project APK is a view
// of the emulator, not an interaction or proof that progress survived a
// restart. No process is run here. Restrict the entire chain to one named
// emulator, an explicit activity and a fresh screenshot inside the project.
func (v *visualProgress) installedView(command string) (frame, pkg string) {
	rest, pkg := v.installTail(command)
	if pkg == "" {
		return "", ""
	}
	before, after := reloadPaths(rest)
	if before != "" || after == "" {
		return "", ""
	}
	return after, pkg
}

// An install, explicit launch and gesture may share a command. Both
// the pre-gesture view and a fresh result must be explicitly requested.
// Reject any step between the start and the first frame except a delay.
func (v *visualProgress) installedGesture(command string) (frames []string, pkg string) {
	rest, pkg := v.installTail(command)
	if pkg == "" {
		return nil, ""
	}
	_, tail, _ := strings.Cut(rest, "&&")
	for tail != "" {
		head, next, _ := strings.Cut(tail, "&&")
		head = strings.TrimSpace(head)
		if adbWait.MatchString(head) {
			tail = next
			continue
		}
		start := appStart.FindStringSubmatch(head)
		if len(start) != 2 || start[1] != pkg {
			return nil, ""
		}
		paths, before := playtestPaths(tail)
		if !before || len(paths) < 2 {
			return nil, ""
		}
		return paths, pkg
	}
	return nil, ""
}

func (v *visualProgress) builtAPK(name string) bool {
	apk := v.projectPath(name)
	if apk == "" {
		return false
	}
	info, err := os.Lstat(apk)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func launched(output, pkg string) bool {
	if pkg == "" {
		return false
	}
	installed, started := false, false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "Success":
			installed = true
		case strings.HasPrefix(line, "Starting: Intent ") && strings.Contains(line, "cmp="+pkg+"/"):
			started = installed
		case strings.HasPrefix(line, "Error"), strings.HasPrefix(line, "Failure"), strings.HasPrefix(line, "Exception"):
			return false
		}
	}
	return started
}

const installedPrompt = "The view follows the requested install and launch. Confirm the app is visible. This is not a tap or a persistence check. In a scene, trace each actor's feet and contact shadows to a visible walkable surface. Look for floating objects over walls, text cut off inside buttons and content under system bars."
