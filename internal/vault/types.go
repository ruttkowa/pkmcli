package vault

import (
	"time"

	"gopkg.in/yaml.v3"
)

type NoteState string

const (
	StateInbox    NoteState = "inbox"
	StateProjects NoteState = "projects"
	StateAreas    NoteState = "areas"
	StateResearch NoteState = "research"
	StateArchive  NoteState = "archive"
)

var AllStates = []NoteState{
	StateInbox,
	StateProjects,
	StateAreas,
	StateResearch,
	StateArchive,
}

type Note struct {
	// Frontmatter fields
	ID      string    `yaml:"id"`
	Title   string    `yaml:"title"`
	Created time.Time `yaml:"created"`
	Updated time.Time `yaml:"updated"`
	State   NoteState `yaml:"state"`
	Project string    `yaml:"project,omitempty"`
	Folder  string    `yaml:"folder,omitempty"`
	Tags    []string  `yaml:"tags,omitempty"`

	// Runtime fields (not serialized)
	Path string `yaml:"-"`
	Body string `yaml:"-"`

	// extra holds frontmatter keys pkm does not know, as YAML key/value node
	// pairs in their original order, so a save never deletes them (#63).
	extra []*yaml.Node
}

type Vault struct {
	Root     string        // absolute path to vault root
	Projects *ProjectStore // persistent project registry
}
