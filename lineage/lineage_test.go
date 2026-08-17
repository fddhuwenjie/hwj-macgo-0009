package lineage_test

import (
	"dataset-lineage/lineage"
	"dataset-lineage/model"
	"dataset-lineage/store"
	"path/filepath"
	"testing"
)

func setup(t *testing.T) (*lineage.Service, *store.FileStore, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	st, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := lineage.NewLineageService(st)
	if err != nil {
		t.Fatal(err)
	}
	return svc, st, path
}

func TestNormalChain(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	// 1. 登记源片段
	src, err := svc.RegisterSourceFragment("ds1", []byte("data1"), map[string]string{"author": "alice"})
	if err != nil {
		t.Fatal(err)
	}
	// 2. 创建快照
	snap, err := svc.CreateSnapshot(src.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 3. 创建转换
	res, err := svc.CreateTransformTask([]string{snap.ID}, model.TransformSpec{Command: "transform"})
	if err != nil {
		t.Fatal(err)
	}
	// 4. 发布
	_, err = svc.PublishVersion(res.ID, "v1.0")
	if err != nil {
		t.Fatal(err)
	}
	// 验证状态
	state := svc.State()
	if len(state.Nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(state.Nodes))
	}
	if _, exists := state.Tags["v1.0"]; !exists {
		t.Fatal("tag not found")
	}
}

func TestFailureAtomicity(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	src1, _ := svc.RegisterSourceFragment("ds1", []byte("d1"), nil)
	src2, _ := svc.RegisterSourceFragment("ds2", []byte("d2"), nil)
	_, _ = svc.CreateSnapshot(src1.ID)
	// 尝试用源片段（非快照）作为输入
	_, err := svc.CreateTransformTask([]string{src2.ID}, model.TransformSpec{Command: "bad"})
	if err == nil {
		t.Fatal("expected error for non-snapshot input")
	}
	// 状态应保持不变
	state := svc.State()
	if len(state.Nodes) != 3 { // src1,src2,snap1
		t.Fatalf("expected 3 nodes, got %d", len(state.Nodes))
	}
	// 确保没有多余边
	if len(state.Edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(state.Edges))
	}
}

func TestRevokeUnpublished(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	src, _ := svc.RegisterSourceFragment("ds", []byte("d"), nil)
	snap, _ := svc.CreateSnapshot(src.ID)
	res, _ := svc.CreateTransformTask([]string{snap.ID}, model.TransformSpec{Command: "t"})
	// 撤销转换结果
	if err := svc.RevokeResult(res.ID); err != nil {
		t.Fatal(err)
	}
	state := svc.State()
	if _, exists := state.Nodes[res.ID]; exists {
		t.Fatal("revoked node still exists")
	}
	if len(state.Nodes) != 2 { // src,snap
		t.Fatalf("expected 2 nodes, got %d", len(state.Nodes))
	}
}

func TestTagDriftPrevented(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	src, _ := svc.RegisterSourceFragment("ds", []byte("d"), nil)
	snap, _ := svc.CreateSnapshot(src.ID)
	_, err := svc.PublishVersion(snap.ID, "v1")
	if err != nil {
		t.Fatal(err)
	}
	// 尝试用同一标签指向另一节点
	_, err = svc.PublishVersion(src.ID, "v1")
	if err == nil {
		t.Fatal("expected tag drift error")
	}
}

func TestStableTopologicalOrder(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	// 构建：src1->snap1, src2->snap2, snap1+snap2 -> res
	src1, _ := svc.RegisterSourceFragment("ds1", []byte("a"), nil)
	src2, _ := svc.RegisterSourceFragment("ds2", []byte("b"), nil)
	snap1, _ := svc.CreateSnapshot(src1.ID)
	snap2, _ := svc.CreateSnapshot(src2.ID)
	_, _ = svc.CreateTransformTask([]string{snap1.ID, snap2.ID}, model.TransformSpec{Command: "merge"})

	order1, err := svc.TopologicalOrder()
	if err != nil {
		t.Fatal(err)
	}
	order2, err := svc.TopologicalOrder()
	if err != nil {
		t.Fatal(err)
	}
	// 稳定性：两次排序结果ID序列相同
	var ids1, ids2 []string
	for _, n := range order1 {
		ids1 = append(ids1, n.ID)
	}
	for _, n := range order2 {
		ids2 = append(ids2, n.ID)
	}
	if len(ids1) != len(ids2) {
		t.Fatal("length mismatch")
	}
	for i := range ids1 {
		if ids1[i] != ids2[i] {
			t.Fatalf("order not stable: %v vs %v", ids1, ids2)
		}
	}
	// 简单校验：src应在snap之前
	for i, n := range order1 {
		if n.ID == snap1.ID {
			if i == 0 {
				t.Fatal("snap should not be first")
			}
			foundSrc := false
			for j := 0; j < i; j++ {
				if order1[j].ID == src1.ID {
					foundSrc = true
					break
				}
			}
			if !foundSrc {
				t.Fatal("src not before snap")
			}
		}
	}
}

func TestRecoveryFromLogs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "recovery.log")
	st, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc, _ := lineage.NewLineageService(st)
	src, _ := svc.RegisterSourceFragment("ds", []byte("data"), nil)
	_, _ = svc.CreateSnapshot(src.ID)
	st.Close()

	// 重新打开
	st2, err := store.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	svc2, err := lineage.NewLineageService(st2)
	if err != nil {
		t.Fatal(err)
	}
	state := svc2.State()
	if len(state.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(state.Nodes))
	}
	if _, exists := state.Nodes[src.ID]; !exists {
		t.Fatal("source missing after recovery")
	}
}

func TestConcurrentAccess(t *testing.T) {
	svc, st, _ := setup(t)
	defer st.Close()

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(i int) {
			defer func() { done <- true }()
			_, err := svc.RegisterSourceFragment("ds", []byte("data"), nil)
			if err != nil {
				t.Errorf("register failed: %v", err)
			}
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	state := svc.State()
	if len(state.Nodes) != 10 {
		t.Fatalf("expected 10 nodes, got %d", len(state.Nodes))
	}
}
