package lineage

import (
	"dataset-lineage/model"
	"sort"
)

func (s *Service) Impact(nodeID string) ([]*model.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, exists := s.state.Nodes[nodeID]; !exists {
		return nil, model.ErrNotFound
	}
	ids := downstreamSet(s.state, nodeID)
	return nodesFromIDs(s.state, ids), nil
}

func (s *Service) Ancestors(nodeID string) ([]*model.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, exists := s.state.Nodes[nodeID]; !exists {
		return nil, model.ErrNotFound
	}
	// 反向邻接表
	radj := make(map[string][]string)
	for _, e := range s.state.Edges {
		radj[e.To] = append(radj[e.To], e.From)
	}
	for id := range radj {
		sort.Strings(radj[id])
	}
	visited := map[string]bool{}
	var result []string
	var dfs func(string)
	dfs = func(id string) {
		if visited[id] {
			return
		}
		visited[id] = true
		for _, parent := range radj[id] {
			if !visited[parent] {
				result = append(result, parent)
				dfs(parent)
			}
		}
	}
	dfs(nodeID)
	return nodesFromIDs(s.state, result), nil
}

func (s *Service) TopologicalOrder() ([]*model.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Kahn算法，稳定排序：优先ID小的节点
	inDegree := make(map[string]int)
	for id := range s.state.Nodes {
		inDegree[id] = 0
	}
	for _, e := range s.state.Edges {
		inDegree[e.To]++
	}
	// 使用小顶堆按ID排序
	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	// 排序队列
	sort.Strings(queue)
	var result []*model.Node
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		result = append(result, cloneNode(s.state.Nodes[id]))
		// 更新邻居入度
		for _, e := range s.state.Edges {
			if e.From == id {
				inDegree[e.To]--
				if inDegree[e.To] == 0 {
					queue = append(queue, e.To)
				}
			}
		}
		sort.Strings(queue)
	}
	if len(result) != len(s.state.Nodes) {
		return nil, model.ErrCycle
	}
	return result, nil
}

func nodesFromIDs(state *model.State, ids []string) []*model.Node {
	var nodes []*model.Node
	for _, id := range ids {
		if n, ok := state.Nodes[id]; ok {
			nodes = append(nodes, cloneNode(n))
		}
	}
	return nodes
}

func cloneNode(node *model.Node) *model.Node {
	if node == nil {
		return nil
	}
	copyNode := *node
	copyNode.Data = append([]byte(nil), node.Data...)
	if node.Metadata != nil {
		copyNode.Metadata = make(map[string]string, len(node.Metadata))
		for key, value := range node.Metadata {
			copyNode.Metadata[key] = value
		}
	}
	return &copyNode
}
