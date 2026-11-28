// Package frontmatter reads and writes markdown files with a YAML header.
package frontmatter

import (
	"bytes"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"
)

const fence = "---"

// Marshal writes meta as YAML front matter followed by body.
func Marshal(meta any, body string) ([]byte, error) {
	head, err := yaml.Marshal(meta)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(fence + "\n")
	b.Write(head)
	b.WriteString(fence + "\n\n")
	b.WriteString(strings.TrimSpace(body))
	b.WriteString("\n")
	return b.Bytes(), nil
}

// Unmarshal reads the front matter into meta and returns the body.
// A file without front matter is returned as body only.
func Unmarshal(data []byte, meta any) (string, error) {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(s, fence+"\n") {
		return s, nil
	}
	rest := s[len(fence)+1:]

	var head, body string
	if strings.HasPrefix(rest, fence) {
		body = rest[len(fence):]
	} else {
		var ok bool
		head, body, ok = strings.Cut(rest, "\n"+fence)
		if !ok {
			return "", errors.New("front matter is not closed")
		}
	}
	if err := yaml.Unmarshal([]byte(head), meta); err != nil {
		return "", err
	}
	return strings.TrimLeft(body, "\n"), nil
}
