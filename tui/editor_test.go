package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useStandInEditor makes a harmless script the user's editor.
func useStandInEditor(t *testing.T, script string) (path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "stand in editor")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "'"+path+"'")
	return path
}

func startSession(t *testing.T, text string) *editSession {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	session, err := startEditSession(text)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func assertNoTemporaryFiles(t *testing.T) {
	t.Helper()
	remaining, err := os.ReadDir(os.Getenv("TMPDIR"))
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) > 0 {
		t.Errorf("%d temporary files remain, first is %s", len(remaining), remaining[0].Name())
	}
}

func TestEditSessionReturnsSavedText(t *testing.T) {
	path := useStandInEditor(t, `
[ "$1" = --wait ] || exit 9
cp "$2" "$2~"
printf ' edited' >> "$2"
`)
	t.Setenv("VISUAL", "'"+path+"' --wait")
	session := startSession(t, "original")

	if !strings.HasSuffix(session.path, ".json") {
		t.Errorf("temporary file %q does not end in .json", session.path)
	}
	for path, want := range map[string]os.FileMode{session.path: 0o600, session.directory: 0o700} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("mode of %s = %o, want %o", path, got, want)
		}
	}

	saved, err := session.finish(session.command.Run())
	if err != nil {
		t.Fatal(err)
	}
	if saved != "original edited" {
		t.Errorf("saved text = %q", saved)
	}
	assertNoTemporaryFiles(t)
}

func TestEditSessionErrors(t *testing.T) {
	tests := []struct {
		name, script, wantError string
	}{
		{"editor exits with an error", "exit 1", "exit status 1"},
		{"editor deletes the file", `rm "$1"`, "reading the edited file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useStandInEditor(t, tt.script)
			session := startSession(t, "original")
			_, err := session.finish(session.command.Run())
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf("error = %v, want it to contain %q", err, tt.wantError)
			}
			assertNoTemporaryFiles(t)
		})
	}
}

func TestEditSessionWithMissingEditor(t *testing.T) {
	t.Setenv("VISUAL", "no-such-editor --wait")
	session := startSession(t, "original")
	_, err := session.finish(session.command.Run())
	if want := `editor "no-such-editor --wait": command not found`; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
	assertNoTemporaryFiles(t)
}

func TestEditorCommand(t *testing.T) {
	tests := []struct {
		visual, editor, want string
	}{
		{"code --wait", "nano", "code --wait"},
		{"", "nano", "nano"},
		{" ", "", "vi"},
	}
	for _, tt := range tests {
		t.Setenv("VISUAL", tt.visual)
		t.Setenv("EDITOR", tt.editor)
		if got := editorCommand(); got != tt.want {
			t.Errorf("VISUAL=%q EDITOR=%q: editor = %q, want %q", tt.visual, tt.editor, got, tt.want)
		}
	}
}
