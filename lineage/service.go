package lineage

import (
	"sync"
	"dataset-lineage/model"
	"dataset-lineage/store"
)

type Service struct {
	mu    sync.RWMutex
	state *model.State
	store store.Store
}

func NewLineageService(st store.Store) (*Service, error) {
	entries, err := st.LoadLogs()
	if err != nil {
		return nil, err
	}
	state := model.NewState()
	for _, e := range entries {
		if err := applyEntry(state, e); err != nil {
			return nil, err
		}
	}
	return &Service{state: state, store: st}, nil
}

func (s *Service) Store() store.Store {
	return s.store
}

func (s *Service) State() *model.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// 返回副本，避免外部修改
	cp := *s.state
	cp.Nodes = make(map[string]*model.Node, len(s.state.Nodes))
	for k, v := range s.state.Nodes {
		nodeCopy := *v
		nodeCopy.Data = append([]byte(nil), v.Data...)
		nodeCopy.Metadata = cloneMap(v.Metadata)
		cp.Nodes[k] = &nodeCopy
	}
	cp.Edges = append([]model.Edge(nil), s.state.Edges...)
	cp.Tags = cloneMap(s.state.Tags)
	return &cp
}

func cloneMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	n := make(map[string]string, len(m))
	for k, v := range m {
		n[k] = v
	}
	return n
}
