package lineage

import (
	"time"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func (s *Service) PublishVersion(nodeID, tag string) (*model.ReleaseTag, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := validateTag(tag); err != nil {
		return nil, err
	}

	if _, exists := s.state.Nodes[nodeID]; !exists {
		return nil, model.ErrNotFound
	}
	if existing, ok := s.state.Tags[tag]; ok && existing != nodeID {
		return nil, model.ErrTagDrift
	}
	// 节点类型可以是快照或转换结果
	if s.state.Nodes[nodeID].Type != model.NodeTypeSnapshot &&
		s.state.Nodes[nodeID].Type != model.NodeTypeTransformResult {
		return nil, model.ErrInvalidType
	}
	entry := store.LogEntry{
		Seq:    s.state.NextID,
		Op:     "publish",
		Tag:    tag,
		NodeID: nodeID,
	}
	if err := applyEntry(s.state, entry); err != nil {
		return nil, err
	}
	if err := s.store.AppendLog(entry); err != nil {
		s.recoverFromLogs()
		return nil, err
	}
	release := &model.ReleaseTag{
		Tag:       tag,
		NodeID:    nodeID,
		CreatedAt: time.Now(),
	}
	return release, nil
}