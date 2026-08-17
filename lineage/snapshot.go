package lineage

import (
	"time"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func (s *Service) CreateSnapshot(fragmentID string) (*model.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	src, exists := s.state.Nodes[fragmentID]
	if !exists {
		return nil, model.ErrNotFound
	}
	if src.Type != model.NodeTypeSourceFragment {
		return nil, model.ErrInvalidType
	}
	id := s.state.NewID("snap")
	node := &model.Node{
		ID:        id,
		Type:      model.NodeTypeSnapshot,
		Data:      append([]byte(nil), src.Data...),
		Metadata:  cloneMap(src.Metadata),
		CreatedAt: time.Now(),
	}
	entry := store.LogEntry{
		Seq:    s.state.NextID - 1,
		Op:     "create_snapshot",
		Node:   node,
		Inputs: []string{fragmentID},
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
