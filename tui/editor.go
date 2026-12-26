package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const (
	defaultEditor            = "vi"
	shellCommandNotFoundExit = 127
)

// editorFunc lets the user edit text outside the app, then passes the saved
// text or an error to done.
type editorFunc func(text string, done func(saved string, err error) tea.Msg) tea.Cmd

func openExternalEditor(text string, done func(saved string, err error) tea.Msg) tea.Cmd {
	session, err := startEditSession(text)
	if err != nil {
		return func() tea.Msg { return done("", err) }
	}
	return tea.ExecProcess(session.command, func(err error) tea.Msg {
		return done(session.finish(err))
	})
}

// editSession is one run of the external editor on a temporary file. The file
// has a private directory of its own, so that backup and swap files the editor
// leaves next to it are deleted too.
type editSession struct {
	editor    string
	directory string
	path      string
	command   *exec.Cmd
}

func startEditSession(text string) (*editSession, error) {
	directory, err := os.MkdirTemp("", "json-comparer-")
	if err != nil {
		return nil, fmt.Errorf("creating a temporary directory: %w", err)
	}
	path := filepath.Join(directory, "document.json")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return nil, errors.Join(fmt.Errorf("writing the temporary file: %w", err), os.RemoveAll(directory))
	}
	editor := editorCommand()
	return &editSession{
		editor:    editor,
		directory: directory,
		path:      path,
		// The shell splits the editor value, so arguments and quoted paths work.
		command: exec.Command("sh", "-c", editor+` "$1"`, "sh", path),
	}, nil
}

// finish returns the saved text and deletes the temporary file.
func (s *editSession) finish(runErr error) (saved string, err error) {
	defer func() {
		if removeErr := os.RemoveAll(s.directory); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("deleting the temporary file: %w", removeErr))
		}
	}()

	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) && exitErr.ExitCode() == shellCommandNotFoundExit {
		return "", fmt.Errorf("editor %q: command not found", s.editor)
	}
	if runErr != nil {
		return "", fmt.Errorf("editor %q: %w", s.editor, runErr)
	}
	content, err := os.ReadFile(s.path)
	if err != nil {
		return "", fmt.Errorf("reading the edited file: %w", err)
	}
	return string(content), nil
}

func editorCommand() string {
	for _, variable := range []string{"VISUAL", "EDITOR"} {
		if editor := strings.TrimSpace(os.Getenv(variable)); editor != "" {
			return editor
		}
	}
	return defaultEditor
}
