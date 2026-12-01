package vault

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const fmDelimiter = "---"

// localTimestampRe matches a created/updated value without a UTC offset, the
// format spec.html, README and AGENTS.md document. YAML decoding into
// time.Time demands an offset, so such notes used to vanish (#41).
var localTimestampRe = regexp.MustCompile(`(?m)^((?:created|updated):[ \t]*)["']?(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2})?)["']?[ \t]*$`)

// withLocalOffsets rewrites offset-less created/updated values in the
// in-memory frontmatter to RFC 3339 in local time. The file itself is not
// touched; the next real save writes the offset.
func withLocalOffsets(fm string) string {
	return localTimestampRe.ReplaceAllStringFunc(fm, func(line string) string {
		m := localTimestampRe.FindStringSubmatch(line)
		for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
			if t, err := time.ParseInLocation(layout, m[2], time.Local); err == nil {
				return m[1] + t.Format(time.RFC3339)
			}
		}
		return line
	})
}

// parseNote splits a raw .md file into frontmatter + body and populates n.
func parseNote(raw []byte, n *Note) error {
	content := strings.TrimPrefix(string(raw), "\xef\xbb\xbf") // strip BOM

	if !strings.HasPrefix(content, fmDelimiter) {
		n.Body = content
		return nil
	}

	// Find closing delimiter
	rest := content[len(fmDelimiter):]
	end := strings.Index(rest, "\n"+fmDelimiter)
	if end == -1 {
		return fmt.Errorf("unclosed frontmatter delimiter")
	}

	fmRaw := rest[:end]
	n.Body = strings.TrimLeft(rest[end+len("\n"+fmDelimiter):], "\n")

	fm := []byte(withLocalOffsets(fmRaw))
	if err := yaml.Unmarshal(fm, n); err != nil {
		return err
	}
	n.extra = unknownKeys(fm)
	return nil
}

// knownKeys are the frontmatter keys the Note struct reads and writes.
var knownKeys = map[string]bool{
	"id": true, "title": true, "created": true, "updated": true,
	"state": true, "project": true, "folder": true, "tags": true,
}

// unknownKeys returns the key/value node pairs of all frontmatter keys pkm
// does not know, in their original order (#63).
func unknownKeys(fm []byte) []*yaml.Node {
	var doc yaml.Node
	if yaml.Unmarshal(fm, &doc) != nil || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	pairs := doc.Content[0].Content
	var extra []*yaml.Node
	for i := 0; i+1 < len(pairs); i += 2 {
		if !knownKeys[pairs[i].Value] {
			extra = append(extra, pairs[i], pairs[i+1])
		}
	}
	return extra
}

// marshalNote serializes a note back to raw .md bytes.
func marshalNote(n *Note) ([]byte, error) {
	var node yaml.Node
	if err := node.Encode(n); err != nil {
		return nil, err
	}
	node.Content = append(node.Content, n.extra...) // keep unknown keys (#63)
	fm, err := yaml.Marshal(&node)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.WriteString(fmDelimiter + "\n")
	buf.Write(fm)
	buf.WriteString(fmDelimiter + "\n")
	if n.Body != "" {
		buf.WriteString("\n")
		buf.WriteString(n.Body)
	}
	return buf.Bytes(), nil
}
