package vault

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func setupVault(t *testing.T) *Vault {
	t.Helper()
	v, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return v
}

// --- frontmatter ---

func TestFrontmatterRoundTrip(t *testing.T) {
	now := time.Date(2026, 6, 24, 15, 30, 0, 0, time.UTC)
	original := &Note{
		ID:      "202606241530",
		Title:   "Docker",
		Created: now,
		Updated: now,
		State:   StateResearch,
		Tags:    []string{"linux", "containers"},
		Body:    "Some body text.\n",
	}

	data, err := marshalNote(original)
	if err != nil {
		t.Fatalf("marshalNote: %v", err)
	}

	parsed := &Note{}
	if err := parseNote(data, parsed); err != nil {
		t.Fatalf("parseNote: %v", err)
	}

	if parsed.ID != original.ID {
		t.Errorf("ID: got %q want %q", parsed.ID, original.ID)
	}
	if parsed.Title != original.Title {
		t.Errorf("Title: got %q want %q", parsed.Title, original.Title)
	}
	if parsed.State != original.State {
		t.Errorf("State: got %q want %q", parsed.State, original.State)
	}
	if len(parsed.Tags) != 2 || parsed.Tags[0] != "linux" {
		t.Errorf("Tags: got %v", parsed.Tags)
	}
	if strings.TrimSpace(parsed.Body) != strings.TrimSpace(original.Body) {
		t.Errorf("Body: got %q want %q", parsed.Body, original.Body)
	}
}

func TestParseMissingFrontmatter(t *testing.T) {
	raw := []byte("Just a plain body.\n")
	n := &Note{}
	if err := parseNote(raw, n); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(n.Body, "Just a plain body") {
		t.Errorf("Body not set, got %q", n.Body)
	}
}

func TestParseUnclosedFrontmatter(t *testing.T) {
	raw := []byte("---\ntitle: Oops\n")
	n := &Note{}
	err := parseNote(raw, n)
	if err == nil {
		t.Error("expected error for unclosed frontmatter")
	}
}

// --- vault CRUD ---

func TestCreateNote(t *testing.T) {
	v := setupVault(t)
	n, err := v.Create("My Note")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if n.Title != "My Note" {
		t.Errorf("Title: %q", n.Title)
	}
	if n.State != StateInbox {
		t.Errorf("State: %q", n.State)
	}
	if n.ID == "" {
		t.Error("ID is empty")
	}
	if _, err := os.Stat(n.Path); err != nil {
		t.Errorf("file not created: %v", err)
	}
}

func TestImportMovesFileByDefault(t *testing.T) {
	v := setupVault(t)
	src := filepath.Join(t.TempDir(), "External Note.md")
	if err := os.WriteFile(src, []byte("some external content"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	n, err := v.Import(src, StateInbox, true)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if n.Title != "External Note" {
		t.Errorf("Title: got %q, want %q", n.Title, "External Note")
	}
	if n.State != StateInbox {
		t.Errorf("State: got %q, want %q", n.State, StateInbox)
	}
	if n.ID == "" {
		t.Error("ID is empty")
	}
	if !strings.Contains(n.Body, "some external content") {
		t.Errorf("Body missing source content: %q", n.Body)
	}
	if _, err := os.Stat(n.Path); err != nil {
		t.Errorf("imported file not created: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("expected source file removed after move, stat err = %v", err)
	}
}

func TestImportCopiesFileWhenMoveFalse(t *testing.T) {
	v := setupVault(t)
	src := filepath.Join(t.TempDir(), "Keep Me.md")
	if err := os.WriteFile(src, []byte("copy me"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	n, err := v.Import(src, StateInbox, false)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if _, err := os.Stat(n.Path); err != nil {
		t.Errorf("imported file not created: %v", err)
	}
	if _, err := os.Stat(src); err != nil {
		t.Errorf("expected source file preserved after copy, stat err = %v", err)
	}
}

func TestImportPreservesExistingTagsButAssignsFreshMetadata(t *testing.T) {
	v := setupVault(t)
	src := filepath.Join(t.TempDir(), "Tagged.md")
	raw := "---\ntags:\n  - foo\n  - bar\nstate: archive\n---\nbody text\n"
	if err := os.WriteFile(src, []byte(raw), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	n, err := v.Import(src, StateProjects, true)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if len(n.Tags) != 2 || n.Tags[0] != "foo" || n.Tags[1] != "bar" {
		t.Errorf("Tags not preserved: %v", n.Tags)
	}
	// State/ID/Created/Updated must reflect the import call, not the
	// source file's own frontmatter (which claimed state: archive).
	if n.State != StateProjects {
		t.Errorf("State: got %q, want overridden to %q", n.State, StateProjects)
	}
}

func TestLoadNote(t *testing.T) {
	v := setupVault(t)
	created, _ := v.Create("Load Me")
	loaded, err := v.Load(created.Path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Title != "Load Me" {
		t.Errorf("Title: %q", loaded.Title)
	}
}

func TestSaveNote(t *testing.T) {
	v := setupVault(t)
	n, _ := v.Create("Save Me")
	n.Tags = []string{"go", "test"}
	if err := v.Save(n); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reloaded, _ := v.Load(n.Path)
	if len(reloaded.Tags) != 2 || reloaded.Tags[0] != "go" {
		t.Errorf("Tags not persisted: %v", reloaded.Tags)
	}
}

func TestSaveLoadCycleDoesNotAccumulateLeadingBlankLines(t *testing.T) {
	v := setupVault(t)
	n, _ := v.Create("Repeated Toggle")
	n.Body = "- [ ] Task A"
	if err := v.Save(n); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Simulate repeated checkbox-toggle round trips: load, re-save unchanged, reload.
	for i := 0; i < 5; i++ {
		reloaded, err := v.Load(n.Path)
		if err != nil {
			t.Fatalf("Load (cycle %d): %v", i, err)
		}
		if strings.HasPrefix(reloaded.Body, "\n") {
			t.Fatalf("cycle %d: Body gained a leading blank line: %q", i, reloaded.Body)
		}
		if reloaded.Body != "- [ ] Task A" {
			t.Fatalf("cycle %d: Body corrupted: %q", i, reloaded.Body)
		}
		if err := v.Save(reloaded); err != nil {
			t.Fatalf("Save (cycle %d): %v", i, err)
		}
	}
}

func TestListAll(t *testing.T) {
	v := setupVault(t)
	v.Create("A")
	v.Create("B")
	v.Create("C")

	notes, err := v.ListAll()
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(notes) != 3 {
		t.Errorf("count: got %d want 3", len(notes))
	}
}

func TestListByState(t *testing.T) {
	v := setupVault(t)
	n1, _ := v.Create("Inbox One")
	n2, _ := v.Create("Inbox Two")
	n3, _ := v.Create("Research One")
	v.SetState(n3, StateResearch)
	_ = n1
	_ = n2

	inbox, _ := v.ListByState(StateInbox)
	if len(inbox) != 2 {
		t.Errorf("inbox count: got %d want 2", len(inbox))
	}
	research, _ := v.ListByState(StateResearch)
	if len(research) != 1 {
		t.Errorf("research count: got %d want 1", len(research))
	}
}

func TestSetState(t *testing.T) {
	v := setupVault(t)
	n, _ := v.Create("Move Me")
	if err := v.SetState(n, StateProjects); err != nil {
		t.Fatalf("SetState: %v", err)
	}
	reloaded, _ := v.Load(n.Path)
	if reloaded.State != StateProjects {
		t.Errorf("State: got %q want %q", reloaded.State, StateProjects)
	}
}

func TestFindByTitle(t *testing.T) {
	v := setupVault(t)
	v.Create("Docker Basics")
	v.Create("Kubernetes Setup")

	n, err := v.FindByTitle("docker")
	if err != nil {
		t.Fatalf("FindByTitle: %v", err)
	}
	if n.Title != "Docker Basics" {
		t.Errorf("Title: %q", n.Title)
	}

	_, err = v.FindByTitle("notexist")
	if err == nil {
		t.Error("expected error for missing note")
	}
}

// --- templates ---

func TestApplyTemplate(t *testing.T) {
	v := setupVault(t)
	tmplDir := filepath.Join(v.Root, "templates")
	os.MkdirAll(tmplDir, 0o755)
	os.WriteFile(filepath.Join(tmplDir, "default.md"), []byte(
		"# {{title}}\nID: {{id}}\nCreated: {{created}}\n",
	), 0o644)

	now := time.Now()
	body := v.ApplyTemplate("202606241530", "Docker", now)
	if !strings.Contains(body, "# Docker") {
		t.Errorf("title not substituted: %q", body)
	}
	if !strings.Contains(body, "202606241530") {
		t.Errorf("id not substituted: %q", body)
	}
}

func TestApplyTemplateNoTemplates(t *testing.T) {
	v := setupVault(t)
	body := v.ApplyTemplate("123", "X", time.Now())
	if body != "" {
		t.Errorf("expected empty string with no templates, got %q", body)
	}
}

func TestNormalizeNotesImportsPlainMarkdownAndLeavesValidNoteUntouched(t *testing.T) {
	v := setupVault(t)
	valid := &Note{
		ID:      "202607271200",
		Title:   "Existing",
		Created: time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC),
		Updated: time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC),
		State:   StateResearch,
		Body:    "keep",
		Path:    filepath.Join(v.NotesDir(), "202607271200 Existing.md"),
	}
	data, err := marshalNote(valid)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(valid.Path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(valid.Path)

	dropped := filepath.Join(v.NotesDir(), "Meeting ideas.md")
	if err := os.WriteFile(dropped, []byte("# Ideas\n\nDiscuss roadmap."), 0o644); err != nil {
		t.Fatal(err)
	}
	notes, err := v.NormalizeNotes()
	if err != nil {
		t.Fatalf("NormalizeNotes: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("got %d notes, want 2", len(notes))
	}
	if _, err := os.Stat(dropped); !os.IsNotExist(err) {
		t.Fatalf("plain source still exists: %v", err)
	}
	after, _ := os.ReadFile(valid.Path)
	if string(after) != string(before) {
		t.Fatal("valid note was rewritten")
	}

	var imported *Note
	for _, n := range notes {
		if n.Title == "Meeting ideas" {
			imported = n
		}
	}
	if imported == nil {
		t.Fatal("normalized note not returned")
	}
	if imported.State != StateInbox || imported.ID == "" {
		t.Fatalf("normalized metadata = %#v", imported)
	}
	if !strings.Contains(imported.Body, "Discuss roadmap.") {
		t.Fatalf("body not preserved: %q", imported.Body)
	}
	if filepath.Base(imported.Path) != Filename(imported.ID, imported.Title) {
		t.Fatalf("path is not canonical: %q", imported.Path)
	}
}

// TestParseTimestampWithoutZone guards #41: spec.html, README and AGENTS.md
// document `created: 2026-06-24T15:30:00` (no UTC offset). Such a note used to
// fail YAML decoding and silently vanish from every list.
func TestParseTimestampWithoutZone(t *testing.T) {
	for name, value := range map[string]string{
		"seconds": "2026-06-24T15:30:00",
		"minutes": "2026-06-24T15:30",
		"quoted":  `"2026-06-24T15:30:00"`,
	} {
		raw := []byte("---\nid: \"202606241530\"\ntitle: Docker\ncreated: " + value + "\nupdated: " + value + "\nstate: research\n---\nBody\n")
		n := &Note{}
		if err := parseNote(raw, n); err != nil {
			t.Fatalf("%s: parseNote: %v", name, err)
		}
		want := time.Date(2026, 6, 24, 15, 30, 0, 0, time.Local)
		if !n.Created.Equal(want) || !n.Updated.Equal(want) {
			t.Errorf("%s: created %v updated %v, want %v (local time)", name, n.Created, n.Updated, want)
		}
		if n.State != StateResearch || n.Title != "Docker" {
			t.Errorf("%s: state %q title %q", name, n.State, n.Title)
		}
	}
}

// TestNoteWithoutZoneIsListedAndNotRewritten: the note shows up, and loading
// or normalizing the vault leaves the file byte-for-byte untouched (#41).
func TestNoteWithoutZoneIsListedAndNotRewritten(t *testing.T) {
	v, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(v.NotesDir(), "202606241530 Docker.md")
	raw := []byte("---\nid: \"202606241530\"\ntitle: Docker\ncreated: 2026-06-24T15:30:00\nupdated: 2026-06-24T15:45:00\nstate: inbox\n---\nBody\n")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := v.NormalizeNotes(); err != nil {
		t.Fatalf("NormalizeNotes: %v", err)
	}
	notes, err := v.ListAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != "Docker" {
		t.Fatalf("ListAll = %d notes, want the Docker note", len(notes))
	}
	if got, _ := os.ReadFile(path); string(got) != string(raw) {
		t.Errorf("file rewritten on load:\n%s", got)
	}
}

// TestUnknownFrontmatterKeysSurviveSave guards #63: keys pkm does not know
// (aliases from Obsidian, cssclass, other tools' fields) used to vanish on
// the first save. They must survive repeated save/load cycles unchanged.
func TestUnknownFrontmatterKeysSurviveSave(t *testing.T) {
	v := setupVault(t)
	path := filepath.Join(v.NotesDir(), "202606241530 Docker.md")
	raw := "---\nid: \"202606241530\"\ntitle: Docker\naliases:\n  - Container Runtime\n  - Moby\ncreated: 2026-06-24T15:30:00+01:00\nupdated: 2026-06-24T15:45:00+01:00\nstate: inbox\ncssclass: wide\npublish: true\n---\nBody\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	var first string
	for cycle := 0; cycle < 3; cycle++ {
		n, err := v.Load(path)
		if err != nil {
			t.Fatalf("cycle %d: Load: %v", cycle, err)
		}
		n.Tags = []string{"linux"}
		if err := v.Save(n); err != nil {
			t.Fatalf("cycle %d: Save: %v", cycle, err)
		}
		got, _ := os.ReadFile(path)
		for _, want := range []string{"aliases:\n    - Container Runtime\n    - Moby\n", "cssclass: wide\n", "publish: true\n", "tags:\n    - linux\n"} {
			if !strings.Contains(string(got), want) {
				t.Errorf("cycle %d: missing %q in:\n%s", cycle, want, got)
			}
		}
		if strings.Index(string(got), "aliases:") > strings.Index(string(got), "cssclass:") {
			t.Errorf("cycle %d: unknown keys lost their order:\n%s", cycle, got)
		}
		// Save stamps `updated`, so compare without that line.
		stable := regexp.MustCompile(`(?m)^updated: .*$`).ReplaceAllString(string(got), "")
		if cycle == 0 {
			first = stable
		} else if stable != first {
			t.Errorf("cycle %d: output changed between saves:\n%s\nvs\n%s", cycle, got, first)
		}
	}
}
