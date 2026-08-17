package lineage

import (
	"time"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func (s *Service) CreateTransformTask(inputIDs []string, spec model.TransformSpec) (*model.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := validateTransformSpec(spec); err != nil {
		return nil, err
	}
	if len(inputIDs) == 0 {
		return nil, model.ErrInputNotFrozen
	}
	// 检查输入均为快照且存在
	for _, in := range inputIDs {
		node, exists := s.state.Nodes[in]
		if !exists {
			return nil, model.ErrNotFound
		}
		if node.Type != model.NodeTypeSnapshot {
			return nil, model.ErrInputNotFrozen
		}
	}
	// 无环检查
	id := s.state.NewID("tfr")
	if hasCycle(s.state, id, inputIDs) {
		return nil, model.ErrCycle
	}
	node := &model.Node{
		ID:        id,
		Type:      model.NodeTypeTransformResult,
		Data:      []byte{}, // 结果数据占位，实际应执行 spec.Command
		CreatedAt: time.Now(),
	}
	entry := store.LogEntry{
		Seq:    s.state.NextID - 1,
		Op:     "create_transform",
		Node:   node,
		Inputs: inputIDs,
		Spec:   &spec,
	}
	if err := applyEntry(s.state, entry); err != nil {
		return nil, err
	}
	if err := s.store.AppendLog(entry); err != nil {
		s.recoverFromLogs()
		return nil, err
	}
	return node, nil
}