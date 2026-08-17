package lineage

import (
	"dataset-lineage/model"
	"dataset-lineage/store"
)

func (s *Service) RevokeResult(nodeID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.state.Nodes[nodeID]; !exists {
		return model.ErrNotFound
	}
	if err := validateRevoke(s.state, nodeID); err != nil {
		return err
	}
	entry := store.LogEntry{
		Seq:    s.state.NextID,
		Op:     "revoke",
		NodeID: nodeID,
	}
	if err := applyEntry(s.state, entry); err != nil {
		return err
	}
	if err := s.store.AppendLog(entry); err != nil {
		s.recoverFromLogs()
		return err
	}
	return nil
}
