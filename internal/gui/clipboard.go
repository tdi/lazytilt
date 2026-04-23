package gui

import (
	"os/exec"
	"runtime"
	"strings"
)

// copyToClipboard writes text to the system clipboard. Returns the name of the
// tool used on success, or an error if no supported clipboard tool is available.
func copyToClipboard(text string) (string, error) {
	candidates := clipboardCandidates()
	var lastErr error
	for _, c := range candidates {
		if _, err := exec.LookPath(c.name); err != nil {
			continue
		}
		cmd := exec.Command(c.name, c.args...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err != nil {
			lastErr = err
			continue
		}
		return c.name, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", errNoClipboardTool
}

type clipCmd struct {
	name string
	args []string
}

func clipboardCandidates() []clipCmd {
	switch runtime.GOOS {
	case "darwin":
		return []clipCmd{{"pbcopy", nil}}
	case "windows":
		return []clipCmd{{"clip", nil}}
	default:
		return []clipCmd{
			{"wl-copy", nil},
			{"xclip", []string{"-selection", "clipboard"}},
			{"xsel", []string{"--clipboard", "--input"}},
		}
	}
}

type clipboardError string

func (e clipboardError) Error() string { return string(e) }

const errNoClipboardTool = clipboardError("no clipboard tool found (install pbcopy/xclip/wl-copy)")
