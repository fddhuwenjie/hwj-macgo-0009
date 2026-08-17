package query

import (
	"sort"
	"dataset-lineage/model"
)

// DepthFromRoot 返回节点在谱系中的最大深度（根深度为 0）。
func (q *Querier) DepthFromRoot(nodeID string) (int, error) {
	ancestors, err := q.svc.Ancestors(nodeID)
	if err != nil {
		return 0, err
	}
	// 深度等于祖先数量，假设无环且每条入边代表一层
	return len(ancestors), nil
}

// PathsTo 返回从所有源节点到目标节点的所有简单路径。
// 每条路径是节点 ID 序列，按 ID 排序。
func (q *Querier) PathsTo(nodeID string) ([][]string, error) {
	state := q.svc.State()
	if _, exists := state.Nodes[nodeID]; !exists {
		return nil, model.ErrNotFound
	}
	// 构建反向邻接表
	radj := make(map[string][]string)
	for _, e := range state.Edges {
		radj[e.To] = append(radj[e.To], e.From)
	}
	var paths [][]string
	var dfs func(current string, path []string)
	dfs = func(current string, path []string) {
		newPath := append([]string(nil), path...)
		newPath = append(newPath, current)
		parents := radj[current]
		if len(parents) == 0 {
			// 到达根节点，反转路径使其从根到目标
			rev := make([]string, len(newPath))
			for i := range newPath {
				rev[i] = newPath[len(newPath)-1-i]
			}
			paths = append(paths, rev)
			return
		}
		sort.Strings(parents)
		for _, p := range parents {
			dfs(p, newPath)
		}
	}
	dfs(nodeID, nil)
	// 排序路径
	sort.Slice(paths, func(i, j int) bool {
		return stringsJoin(paths[i]) < stringsJoin(paths[j])
	})
	return paths, nil
}

func stringsJoin(ids []string) string {
	result := ""
	for i, id := range ids {
		if i > 0 {
			result += "|"
		}
		result += id
	}
	return result
}

// Subgraph 返回包含指定节点及其所有边（两端都在集合内）的子图状态。
func (q *Querier) Subgraph(nodeIDs []string) (*model.State, error) {
	full := q.svc.State()
	sub := model.NewState()
	nodeSet := make(map[string]bool)
	for _, id := range nodeIDs {
		if _, exists := full.Nodes[id]; !exists {
			return nil, model.ErrNotFound
		}
		nodeSet[id] = true
	}
	for id := range nodeSet {
		if n, ok := full.Nodes[id]; ok {
			sub.Nodes[id] = n // 浅拷贝节点，数据不修改
		}
	}
	for _, e := range full.Edges {
		if nodeSet[e.From] && nodeSet[e.To] {
			sub.Edges = append(sub.Edges, e)
		}
	}
	// 复制 tags 中指向子图节点的部分
	for tag, nodeID := range full.Tags {
		if nodeSet[nodeID] {
			sub.Tags[tag] = nodeID
		}
	}
	sub.NextID = full.NextID
	return sub, nil
}