package lineage_test

import (
	"path/filepath"
	"testing"

	"dataset-lineage/lineage"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func TestContinueWritingAfterPublishedLineageReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "published-lineage.log")
	firstStore, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := lineage.NewLineageService(firstStore)
	if err != nil {
		t.Fatal(err)
	}

	source, err := first.RegisterSourceFragment("dataset-a", []byte("raw-a"), nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := first.CreateSnapshot(source.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err := first.CreateTransformTask(
		[]string{snapshot.ID},
		model.TransformSpec{Command: "normalize"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.PublishVersion(result.ID, "release-1"); err != nil {
		t.Fatal(err)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatal(err)
	}

	secondStore, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer secondStore.Close()
	second, err := lineage.NewLineageService(secondStore)
	if err != nil {
		t.Fatal(err)
	}
	next, err := second.RegisterSourceFragment("dataset-b", []byte("raw-b"), nil)
	if err != nil {
		t.Fatalf("registering after reopen failed: %v", err)
	}
	if next.ID == source.ID || next.ID == snapshot.ID || next.ID == result.ID {
		t.Fatalf("new source reused an existing ID: %s", next.ID)
	}
	state := second.State()
	if len(state.Nodes) != 4 {
		t.Fatalf("expected published lineage plus new source, got %d nodes", len(state.Nodes))
	}
	if state.Tags["release-1"] != result.ID {
		t.Fatalf("published label changed after continued write: %q", state.Tags["release-1"])
	}
}
