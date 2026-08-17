package lineage

import (
	"time"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func (s *Service) RegisterSourceFragment(datasetID string, data []byte, metadata map[string]string) (*model.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := validateDatasetID(datasetID); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, ErrNilData
	}
	if err := validateMetadata(metadata); err != nil {
		return nil, err
	}

	id := s.state.NewID("src")
	node := &model.Node{
		ID:        id,
		Type:      model.NodeTypeSourceFragment,
		Data:      append([]byte(nil), data...),
		Metadata:  cloneMap(metadata),
		CreatedAt: time.Now(),
	}
	entry := store.LogEntry{
		Seq:  s.state.NextID - 1,
		Op:   "register_source",
		Node: node,
	}
	if err := applyEntry(s.state, entry); err != nil {
		return nil, err
	}
	if err := s.store.AppendLog(entry); err != nil {
		// 回滚内存（重新加载或逆向操作）
		// 简单处理：重新初始化状态？为了保持一致性，这里从日志重放重建
		s.recoverFromLogs()
		return nil, err
	}
	return node, nil
}

func (s *Service) recoverFromLogs() {
	entries, err := s.store.LoadLogs()
	if err != nil {
		panic(err)
	}
	state := model.NewState()
	for _, e := range entries {
		if err := applyEntry(state, e); err != nil {
			panic(err)
		}
	}
	s.state = state
}