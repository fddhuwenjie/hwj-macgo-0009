package query_test

import (
	"testing"
	"path/filepath"
	"dataset-lineage/lineage"
	"dataset-lineage/query"
	"dataset-lineage/store"
	"dataset-lineage/model"
)

func setupQuery(t *testing.T) (*query.Querier, *lineage.Service, *store.FileStore) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "query.log")
	st, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := lineage.NewLineageService(st)
	if err != nil {
		t.Fatal(err)
	}
	return query.NewQuerier(svc), svc, st
}

func TestDepthFromRoot(t *testing.T) {
	q, svc, st := setupQuery(t)
	defer st.Close()

	src, _ := svc.RegisterSourceFragment("ds", []byte("d"), nil)
	snap, _ := svc.CreateSnapshot(src.ID)
	res, _ := svc.CreateTransformTask([]string{snap.ID}, model.TransformSpec{Command: "run"})

	depth, err := q.DepthFromRoot(res.ID)
	if err != nil {
		t.Fatal(err)
	}
	if depth != 2 {
		t.Fatalf("expected depth 2, got %d", depth)
	}

	depthSrc, err := q.DepthFromRoot(src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if depthSrc != 0 {
		t.Fatalf("expected depth 0, got %d", depthSrc)
	}
}

func TestPathsTo(t *testing.T) {
	q, svc, st := setupQuery(t)
	defer st.Close()

	src1, _ := svc.RegisterSourceFragment("ds1", []byte("a"), nil)
	src2, _ := svc.RegisterSourceFragment("ds2", []byte("b"), nil)
	snap1, _ := svc.CreateSnapshot(src1.ID)
	snap2, _ := svc.CreateSnapshot(src2.ID)
	res, _ := svc.CreateTransformTask([]string{snap1.ID, snap2.ID}, model.TransformSpec{Command: "merge"})

	paths, err := q.PathsTo(res.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}
	// 每条路径应包含3个节点（src->snap->res）
	for _, p := range paths {
		if len(p) != 3 {
			t.Fatalf("expected path length 3, got %d", len(p))
		}
	}
}

func TestSubgraph(t *testing.T) {
	q, svc, st := setupQuery(t)
	defer st.Close()

	src1, _ := svc.RegisterSourceFragment("ds1", []byte("a"), nil)
	src2, _ := svc.RegisterSourceFragment("ds2", []byte("b"), nil)
	snap1, _ := svc.CreateSnapshot(src1.ID)
	snap2, _ := svc.CreateSnapshot(src2.ID)
	res, _ := svc.CreateTransformTask([]string{snap1.ID, snap2.ID}, model.TransformSpec{Command: "merge"})

	sub, err := q.Subgraph([]string{src1.ID, snap1.ID, res.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(sub.Nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(sub.Nodes))
	}
	if len(sub.Edges) != 2 { // src1->snap1, snap1->res
		t.Fatalf("expected 2 edges, got %d", len(sub.Edges))
	}
}