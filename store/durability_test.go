package store_test

import (
	"os"
	"path/filepath"
	"testing"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func TestAppendLogDurableAndSync(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "durable.log")
	fs, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fs.Close()

	entry := store.LogEntry{Seq: 1, Op: "register_source", Node: &model.Node{ID: "src-1", Type: model.NodeTypeSourceFragment}}
	if err := fs.AppendLogDurable(entry); err != nil {
		t.Fatal(err)
	}
	// 检查文件存在且大小大于0
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("file should not be empty")
	}
	if err := fs.Sync(); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryInfo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "info.log")
	fs, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fs.Close()

	// 空文件
	size, offset, err := fs.RecoveryInfo()
	if err != nil {
		t.Fatal(err)
	}
	if size != 0 || offset != 0 {
		t.Fatalf("expected 0,0 got %d,%d", size, offset)
	}

	entry := store.LogEntry{Seq: 1, Op: "register_source", Node: &model.Node{ID: "src-1", Type: model.NodeTypeSourceFragment}}
	if err := fs.AppendLog(entry); err != nil {
		t.Fatal(err)
	}
	size, offset, err = fs.RecoveryInfo()
	if err != nil {
		t.Fatal(err)
	}
	if size == 0 || offset == 0 || offset > size {
		t.Fatalf("invalid recovery info: size=%d offset=%d", size, offset)
	}
}