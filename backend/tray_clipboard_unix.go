//go:build linux || darwin

package main

import (
	"os/exec"
	"runtime"
	"strings"
)

// clipboardCandidate is one clipboard command-line tool and its arguments.
type clipboardCandidate struct {
	name string
	args []string
}

// clipboardCandidates lists the environment tools per platform, in preference
// order. TRA-R06: wl-copy/xclip/xsel on Linux, pbcopy on macOS.
func clipboardCandidates(goos string) []clipboardCandidate {
	if goos == "darwin" {
		return []clipboardCandidate{{name: "pbcopy"}}
	}
	return []clipboardCandidate{
		{name: "wl-copy"},
		{name: "xclip", args: []string{"-selection", "clipboard"}},
		{name: "xsel", args: []string{"-ib"}},
	}
}

// platformClipboardWriter returns a writer using the first available
// clipboard tool, or nil when none exists — TRA-R06: the menu item is then
// disabled. On Linux the command goes through hostCommand so it reaches the
// host session inside Flatpak.
func platformClipboardWriter() func(string) error {
	lookPath := exec.LookPath
	for _, c := range clipboardCandidates(runtime.GOOS) {
		if _, err := lookPath(c.name); err == nil {
			cand := c
			return func(text string) error {
				var cmd *exec.Cmd
				if runtime.GOOS == "linux" {
					args := append([]string{cand.name}, cand.args...)
					cmd = hostCommand(args[0], args[1:]...)
				} else {
					cmd = exec.Command(cand.name, cand.args...)
				}
				cmd.Stdin = strings.NewReader(text)
				return cmd.Run()
			}
		}
	}
	return nil
}
