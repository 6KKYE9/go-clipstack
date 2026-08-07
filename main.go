package main

import (
	"flag"
	"fmt"
	"os"

	"go-clipstack/internal/clip"
)

var storePath = "clipstack.json"

func run() error {
	push := flag.String("push", "", "压入剪贴板")
	pop := flag.Bool("pop", false, "弹出栈顶")
	peek := flag.Bool("peek", false, "只看栈顶")
	list := flag.Bool("list", false, "列出全部")
	clear := flag.Bool("clear", false, "清空")
	max := flag.Int("max", 50, "最大容量")
	flag.Parse()

	s, err := clip.Load(storePath, *max)
	if err != nil {
		return err
	}

	switch {
	case *push != "":
		s.Push(*push)
		s.Save()
		fmt.Println("已压入")
	case *pop:
		e, ok := s.Pop()
		if ok {
			s.Save()
			fmt.Println(e.Text)
		} else {
			fmt.Println("栈空")
		}
	case *peek:
		e, ok := s.Peek()
		if ok {
			fmt.Println(e.Text)
		}
	case *clear:
		s.Clear()
		s.Save()
		fmt.Println("已清空")
	case *list:
		for _, e := range s.List() {
			fmt.Printf("#%d: %s\n", e.Index, e.Text)
		}
	default:
		for _, e := range s.List() {
			fmt.Printf("#%d: %s\n", e.Index, e.Text)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
