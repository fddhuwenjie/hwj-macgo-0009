package store_test

import (
	"dataset-lineage/model"
	"dataset-lineage/store"
	"os"
	"path/filepath"
	"testing"
)

func TestLogAppendAndRecover(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	fs, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	entries := []store.LogEntry{
		{Seq: 1, Op: "register_source", Node: &model.Node{ID: "src-1", Type: model.NodeTypeSourceFragment}},
		{Seq: 2, Op: "create_snapshot", Node: &model.Node{ID: "snap-1", Type: model.NodeTypeSnapshot}, Inputs: []string{"src-1"}},
	}
	for _, e := range entries {
		if err := fs.AppendLog(e); err != nil {
			t.Fatal(err)
		}
	}
	fs.Close()

	fs2, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fs2.Close()
	loaded, err := fs2.LoadLogs()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != len(entries) {
		t.Fatalf("expected %d entries, got %d", len(entries), len(loaded))
	}
}

func TestTruncateOnCorruption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.log")
	fs, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	// 写入一条完整记录
	e := store.LogEntry{Seq: 1, Op: "register_source", Node: &model.Node{ID: "src-1", Type: model.NodeTypeSourceFragment}}
	if err := fs.AppendLog(e); err != nil {
		t.Fatal(err)
	}
	validInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	validSize := validInfo.Size()
	fs.Close()
	// 手动向文件追加损坏数据（半个头部）
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	f.Write([]byte{0x01, 0x02})
	f.Close()

	fs2, _ := store.NewFileStore(path)
	defer fs2.Close()
	entries, err := fs2.LoadLogs()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 valid entry, got %d", len(entries))
	}
	truncatedInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if truncatedInfo.Size() != validSize {
		t.Fatalf("expected corrupt tail truncated to %d, got %d", validSize, truncatedInfo.Size())
	}

	second := store.LogEntry{
		Seq:    2,
		Op:     "create_snapshot",
		Node:   &model.Node{ID: "snap-1", Type: model.NodeTypeSnapshot},
		Inputs: []string{"src-1"},
	}
	if err := fs2.AppendLog(second); err != nil {
		t.Fatal(err)
	}
	if err := fs2.Close(); err != nil {
		t.Fatal(err)
	}

	fs3, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fs3.Close()
	reopened, err := fs3.LoadLogs()
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened) != 2 || reopened[1].Node == nil || reopened[1].Node.ID != "snap-1" {
		t.Fatalf("expected two valid records after reopen, got %#v", reopened)
	}
}
