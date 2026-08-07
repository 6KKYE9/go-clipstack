package clip

import (
	"testing"
)

func TestPushPop(t *testing.T) {
	s := testStore(t)
	s.Push("hello")
	s.Push("world")

	e, ok := s.Pop()
	if !ok || e.Text != "world" {
		t.Fatalf("pop 应为 world，得到 %q", e.Text)
	}
	e, ok = s.Pop()
	if !ok || e.Text != "hello" {
		t.Fatalf("pop 应为 hello，得到 %q", e.Text)
	}
}

func TestPeek(t *testing.T) {
	s := testStore(t)
	s.Push("top")
	e, ok := s.Peek()
	if !ok || e.Text != "top" {
		t.Fatal("peek 应为 top")
	}
	if len(s.stack) != 1 {
		t.Fatal("peek 不应移除")
	}
}

func TestMaxCap(t *testing.T) {
	s := testStore(t)
	s.max = 2
	for i := 0; i < 5; i++ {
		s.Push("x")
	}
	if len(s.stack) != 2 {
		t.Fatalf("超出容量应裁剪，实际 %d", len(s.stack))
	}
}

func TestSaveReload(t *testing.T) {
	p := t.TempDir() + "/clip.json"
	s, _ := Load(p, 10)
	s.Push("test")
	s.Save()

	s2, _ := Load(p, 10)
	e, ok := s2.Pop()
	if !ok || e.Text != "test" {
		t.Fatal("重新加载后数据应一致")
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	s, _ := Load(t.TempDir()+"/clip.json", 10)
	return s
}
