package lineage_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"dataset-lineage/lineage"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func TestRegisterSourceFragmentValidation(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	// 空 dataset ID
	_, err := svc.RegisterSourceFragment("", []byte("data"), nil)
	if err == nil {
		t.Fatal("expected error for empty dataset ID")
	}
	// nil data
	_, err = svc.RegisterSourceFragment("ds", nil, nil)
	if err == nil {
		t.Fatal("expected error for nil data")
	}
	// 非法元数据键
	_, err = svc.RegisterSourceFragment("ds", []byte("data"), map[string]string{"bad key": "value"})
	if err == nil {
		t.Fatal("expected error for invalid metadata key")
	}
	// 正常注册应成功
	_, err = svc.RegisterSourceFragment("good_ds", []byte("data"), map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestPublishVersionValidation(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	src, _ := svc.RegisterSourceFragment("ds", []byte("data"), nil)
	snap, _ := svc.CreateSnapshot(src.ID)

	// 非法标签
	_, err := svc.PublishVersion(snap.ID, "bad tag")
	if err == nil {
		t.Fatal("expected error for invalid tag")
	}
	// 合法标签
	_, err = svc.PublishVersion(snap.ID, "v1.0")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestTransformValidation(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	src, _ := svc.RegisterSourceFragment("ds", []byte("data"), nil)
	snap, _ := svc.CreateSnapshot(src.ID)

	// 空命令
	_, err := svc.CreateTransformTask([]string{snap.ID}, model.TransformSpec{Command: ""})
	if err == nil {
		t.Fatal("expected error for empty command")
	}
	// 正常
	_, err = svc.CreateTransformTask([]string{snap.ID}, model.TransformSpec{Command: "run"})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestMultiLevelLineageSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi-level.log")
	st, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := lineage.NewLineageService(st)
	if err != nil {
		t.Fatal(err)
	}

	srcA, err := svc.RegisterSourceFragment("dataset-a", []byte("a"), nil)
	if err != nil {
		t.Fatal(err)
	}
	srcB, err := svc.RegisterSourceFragment("dataset-b", []byte("b"), nil)
	if err != nil {
		t.Fatal(err)
	}
	snapA, err := svc.CreateSnapshot(srcA.ID)
	if err != nil {
		t.Fatal(err)
	}
	snapB, err := svc.CreateSnapshot(srcB.ID)
	if err != nil {
		t.Fatal(err)
	}
	merged, err := svc.CreateTransformTask(
		[]string{snapB.ID, snapA.ID},
		model.TransformSpec{Command: "merge"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishVersion(merged.ID, "release-1"); err != nil {
		t.Fatal(err)
	}

	ancestorsBefore, err := svc.Ancestors(merged.ID)
	if err != nil {
		t.Fatal(err)
	}
	orderBefore, err := svc.TopologicalOrder()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	recovered, err := lineage.NewLineageService(reopened)
	if err != nil {
		t.Fatal(err)
	}
	ancestorsAfter, err := recovered.Ancestors(merged.ID)
	if err != nil {
		t.Fatal(err)
	}
	orderAfter, err := recovered.TopologicalOrder()
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(nodeIDs(ancestorsBefore), nodeIDs(ancestorsAfter)) {
		t.Fatalf("ancestor set changed after reopen: %v vs %v", nodeIDs(ancestorsBefore), nodeIDs(ancestorsAfter))
	}
	if !reflect.DeepEqual(nodeIDs(orderBefore), nodeIDs(orderAfter)) {
		t.Fatalf("topological order changed after reopen: %v vs %v", nodeIDs(orderBefore), nodeIDs(orderAfter))
	}
	if got := recovered.State().Tags["release-1"]; got != merged.ID {
		t.Fatalf("release tag moved after reopen: got %q want %q", got, merged.ID)
	}
	newSource, err := recovered.RegisterSourceFragment("dataset-c", []byte("c"), nil)
	if err != nil {
		t.Fatalf("write after reopen failed: %v", err)
	}
	if newSource.ID == srcA.ID || newSource.ID == srcB.ID {
		t.Fatalf("write after reopen reused an existing ID: %s", newSource.ID)
	}
	if len(recovered.State().Nodes) != 6 {
		t.Fatalf("write after reopen replaced existing state: %#v", recovered.State().Nodes)
	}
	if err := recovered.RevokeResult(merged.ID); err == nil {
		t.Fatal("published result must remain protected from revocation after reopen")
	}
}

func TestQueryResultsCannotMutateServiceState(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	source, err := svc.RegisterSourceFragment(
		"dataset-safe-copy",
		[]byte("original"),
		map[string]string{"owner": "research"},
	)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := svc.CreateSnapshot(source.ID)
	if err != nil {
		t.Fatal(err)
	}
	ancestors, err := svc.Ancestors(snapshot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ancestors) != 1 {
		t.Fatalf("expected one ancestor, got %d", len(ancestors))
	}
	ancestors[0].Data[0] = 'X'
	ancestors[0].Metadata["owner"] = "changed"

	state := svc.State()
	if string(state.Nodes[source.ID].Data) != "original" {
		t.Fatalf("query result mutated stored data: %q", state.Nodes[source.ID].Data)
	}
	if state.Nodes[source.ID].Metadata["owner"] != "research" {
		t.Fatalf("query result mutated stored metadata: %#v", state.Nodes[source.ID].Metadata)
	}
}

func nodeIDs(nodes []*model.Node) []string {
	ids := make([]string, 0, len(nodes))
	for _, node := range nodes {
		ids = append(ids, node.ID)
	}
	return ids
}
