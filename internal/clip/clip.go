package clip

import (
	"encoding/json"
	"fmt"
	"os"
)

type Entry struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

type Store struct {
	path  string
	stack []Entry
	next  int
	max   int
}

func Load(path string, max int) (*Store, error) {
	s := &Store{path: path, max: max, next: 1}
	if max <= 0 {
		s.max = 50
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	return s, json.Unmarshal(data, &s.stack)
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.stack, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) Push(text string) {
	e := Entry{Index: s.next, Text: text}
	s.next++
	// 插到最前面
	s.stack = append([]Entry{e}, s.stack...)
	// 裁剪
	if len(s.stack) > s.max {
		s.stack = s.stack[:s.max]
	}
}

func (s *Store) Pop() (Entry, bool) {
	if len(s.stack) == 0 {
		return Entry{}, false
	}
	e := s.stack[0]
	s.stack = s.stack[1:]
	return e, true
}

func (s *Store) Peek() (Entry, bool) {
	if len(s.stack) == 0 {
		return Entry{}, false
	}
	return s.stack[0], true
}

func (s *Store) List() []Entry {
	out := make([]Entry, len(s.stack))
	copy(out, s.stack)
	return out
}

func (s *Store) Clear() {
	s.stack = nil
}

var _ = fmt.Println
