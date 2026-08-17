package lineage

import (
	"dataset-lineage/model"
	"dataset-lineage/store"
	"fmt"
	"sort"
)

func applyEntry(state *model.State, e store.LogEntry) error {
	switch e.Op {
	case "register_source":
		if e.Node == nil {
			return fmt.Errorf("缺少节点")
		}
		if _, exists := state.Nodes[e.Node.ID]; exists {
			return model.ErrAlreadyExists
		}
		state.Nodes[e.Node.ID] = e.Node
	case "create_snapshot":
		if e.Node == nil || len(e.Inputs) != 1 {
			return fmt.Errorf("快照参数错误")
		}
		srcID := e.Inputs[0]
		if _, exists := state.Nodes[srcID]; !exists {
			return model.ErrNotFound
		}
		if state.Nodes[srcID].Type != model.NodeTypeSourceFragment {
			return model.ErrInvalidType
		}
		if _, exists := state.Nodes[e.Node.ID]; exists {
			return model.ErrAlreadyExists
		}
		state.Nodes[e.Node.ID] = e.Node
		state.Edges = append(state.Edges, model.Edge{From: srcID, To: e.Node.ID})
	case "create_transform":
		if e.Node == nil || e.Spec == nil || len(e.Inputs) == 0 {
			return fmt.Errorf("转换参数错误")
		}
		// 检查输入均为快照
		for _, in := range e.Inputs {
			if _, exists := state.Nodes[in]; !exists {
				return model.ErrNotFound
			}
			if state.Nodes[in].Type != model.NodeTypeSnapshot {
				return model.ErrInputNotFrozen
			}
		}
		if _, exists := state.Nodes[e.Node.ID]; exists {
			return model.ErrAlreadyExists
		}
		// 检查无环（添加边后）
		if hasCycle(state, e.Node.ID, e.Inputs) {
			return model.ErrCycle
		}
		state.Nodes[e.Node.ID] = e.Node
		for _, in := range e.Inputs {
			state.Edges = append(state.Edges, model.Edge{From: in, To: e.Node.ID})
		}
	case "revoke":
		if e.NodeID == "" {
			return fmt.Errorf("缺少节点ID")
		}
		if _, exists := state.Nodes[e.NodeID]; !exists {
			return model.ErrNotFound
		}
		// 检查未发布和下游未发布
		if err := validateRevoke(state, e.NodeID); err != nil {
			return err
		}
		// 删除相关节点和边
		removeNode(state, e.NodeID)
	case "publish":
		if e.Tag == "" || e.NodeID == "" {
			return fmt.Errorf("发布参数错误")
		}
		if _, exists := state.Nodes[e.NodeID]; !exists {
			return model.ErrNotFound
		}
		if existing, ok := state.Tags[e.Tag]; ok && existing != e.NodeID {
			return model.ErrTagDrift
		}
		state.Tags[e.Tag] = e.NodeID
	default:
		return fmt.Errorf("未知操作类型: %s", e.Op)
	}
	// Node creation increments NextID before the live entry is applied. Replay
	// must reconstruct the same counter so writes after reopen cannot reuse IDs.
	if e.Node != nil && e.Seq >= state.NextID {
		state.NextID = e.Seq + 1
	}
	return nil
}

func hasCycle(state *model.State, newNodeID string, inputs []string) bool {
	// 在现有图上加入候选边，再用三色 DFS 检查整个图。
	adj := make(map[string][]string)
	for _, e := range state.Edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	for _, in := range inputs {
		adj[in] = append(adj[in], newNodeID)
	}

	const (
		unvisited = iota
		visiting
		visited
	)
	colors := make(map[string]int, len(state.Nodes)+1)
	var visit func(string) bool
	visit = func(id string) bool {
		if colors[id] == visiting {
			return true
		}
		if colors[id] == visited {
			return false
		}
		colors[id] = visiting
		for _, next := range adj[id] {
			if visit(next) {
				return true
			}
		}
		colors[id] = visited
		return false
	}
	for id := range state.Nodes {
		if colors[id] == unvisited && visit(id) {
			return true
		}
	}
	return colors[newNodeID] == unvisited && visit(newNodeID)
}

func validateRevoke(state *model.State, nodeID string) error {
	// 节点本身未发布
	for _, nid := range state.Tags {
		if nid == nodeID {
			return model.ErrPublished
		}
	}
	// 所有下游（直接、间接）均未发布
	downstream := downstreamSet(state, nodeID)
	for _, nid := range downstream {
		for _, tagNode := range state.Tags {
			if tagNode == nid {
				return model.ErrPublished
			}
		}
	}
	return nil
}

func downstreamSet(state *model.State, start string) []string {
	adj := make(map[string][]string)
	for _, e := range state.Edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	for id := range adj {
		sort.Strings(adj[id])
	}
	visited := map[string]bool{}
	var result []string
	var dfs func(string)
	dfs = func(id string) {
		if visited[id] {
			return
		}
		visited[id] = true
		for _, next := range adj[id] {
			if !visited[next] {
				result = append(result, next)
				dfs(next)
			}
		}
	}
	dfs(start)
	return result
}

func removeNode(state *model.State, nodeID string) {
	// 删除节点及其出边和下游孤立节点（未发布）
	toDelete := []string{nodeID}
	for i := 0; i < len(toDelete); i++ {
		id := toDelete[i]
		delete(state.Nodes, id)
		// 移除相邻边，并检查下游是否变为孤立
		var newEdges []model.Edge
		affectedDownstream := map[string]bool{}
		for _, e := range state.Edges {
			if e.From == id || e.To == id {
				if e.From == id {
					affectedDownstream[e.To] = true
				}
				continue
			}
			newEdges = append(newEdges, e)
		}
		state.Edges = newEdges
		// 检查受影响的节点是否还有入边，若无且未在删除列表中且未发布，则加入删除
		for nid := range affectedDownstream {
			if _, exists := state.Nodes[nid]; !exists {
				continue
			}
			hasIncoming := false
			for _, e := range state.Edges {
				if e.To == nid {
					hasIncoming = true
					break
				}
			}
			if !hasIncoming {
				// 检查是否已发布
				published := false
				for _, tagNode := range state.Tags {
					if tagNode == nid {
						published = true
						break
					}
				}
				if !published {
					toDelete = append(toDelete, nid)
				}
			}
		}
	}
}
