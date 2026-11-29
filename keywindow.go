package teakit

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
)

//go:embed keywindow.js
var keyWindowScript string

const osascript = "/usr/bin/osascript"

// keyWindow is the macOS window that receives one key while it is open. The
// key is pressed there, so that it gets what a terminal cannot: Globe and
// Command combinations, and the hotkeys macOS itself uses, which stay off
// while it has the focus.
type keyWindow struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	opened bool
}

// windowLine is a line the window w wrote; err is set when it ended without
// one.
type windowLine struct {
	w    *keyWindow
	line string
	err  error
}

// windowUsable reports whether a window can open where the user is. One
// opened over SSH would appear on the remote machine's display.
func windowUsable() bool {
	if runtime.GOOS != "darwin" || os.Getenv("SSH_CONNECTION")+os.Getenv("SSH_TTY") != "" {
		return false
	}
	info, err := os.Stat(osascript)
	return err == nil && info.Mode()&0o111 != 0
}

// openWindow opens a window titled title, whose buttons take the values off
// and fixed; either may be empty.
func openWindow(title, off, fixed string) (*keyWindow, error) {
	cmd := exec.Command(osascript, "-l", "JavaScript", "-e", keyWindowScript)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	w := &keyWindow{cmd: cmd, in: in, out: bufio.NewReader(out)}
	title = strings.ReplaceAll(title, "\n", " ")
	if _, err := fmt.Fprintf(in, "%s\n%s\n%s\n", title, off, fixed); err != nil {
		w.close()
		return nil, err
	}
	return w, nil
}

// read waits for the window's next line.
func (w *keyWindow) read() tea.Msg {
	line, err := w.out.ReadString('\n')
	if err != nil {
		return windowLine{w: w, err: err}
	}
	return windowLine{w: w, line: strings.TrimSuffix(line, "\n")}
}

// reply answers a key the window sent.
func (w *keyWindow) reply(ok bool, text string) {
	word := "no"
	if ok {
		word = "ok"
	}
	fmt.Fprintf(w.in, "%s %s\n", word, strings.ReplaceAll(text, "\n", " "))
}

// wait lets the window close by itself once the key that ended it is
// released, since a held key would repeat into the terminal.
func (w *keyWindow) wait() tea.Msg {
	w.cmd.Wait()
	return nil
}

func (w *keyWindow) close() {
	w.in.Close()
	w.cmd.Process.Kill()
	go w.cmd.Wait()
}
