package model

import (
	"errors"
	"sort"
	"time"
)

// CopyState 返回状态的深拷贝。
func CopyState(s *State) *State {
	if s == nil {
		return NewState()
	}
	cp := &State{
		Nodes:  make(map[string]*Node, len(s.Nodes)),
		Edges:  append([]Edge(nil), s.Edges...),
		Tags:   make(map[string]string, len(s.Tags)),
		NextID: s.NextID,
	}
	for k, v := range s.Nodes {
		n := *v
		n.Data = append([]byte(nil), v.Data...)
		n.Metadata = cloneStringMap(v.Metadata)
		cp.Nodes[k] = &n
	}
	for k, v := range s.Tags {
		cp.Tags[k] = v
	}
	return cp
}

func cloneStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	n := make(map[string]string, len(m))
	for k, v := range m {
		n[k] = v
	}
	return n
}

// SortedNodeIDs 返回按 ID 排序的节点 ID 列表。
func (s *State) SortedNodeIDs() []string {
	ids := make([]string, 0, len(s.Nodes))
	for id := range s.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// NodeTypes 统计各种类型节点的数量。
func (s *State) NodeTypes() map[NodeType]int {
	counts := make(map[NodeType]int)
	for _, n := range s.Nodes {
		counts[n.Type]++
	}
	return counts
}

// FindNodeByType 返回第一个匹配类型的节点，若无则返回 nil。
func (s *State) FindNodeByType(t NodeType) *Node {
	for _, n := range s.Nodes {
		if n.Type == t {
			return n
		}
	}
	return nil
}

// ValidateNode 检查节点字段是否合法。
func ValidateNode(n *Node) error {
	if n == nil {
		return ErrInvalidNode
	}
	if n.ID == "" {
		return ErrEmptyNodeID
	}
	if n.Type == "" {
		return ErrEmptyNodeType
	}
	if n.CreatedAt.IsZero() {
		return ErrZeroCreatedAt
	}
	return nil
}

var (
	ErrInvalidNode   = errors.New("节点为 nil")
	ErrEmptyNodeID   = errors.New("节点 ID 为空")
	ErrEmptyNodeType = errors.New("节点类型为空")
	ErrZeroCreatedAt = errors.New("节点创建时间为零值")
)

// Ensure time import is used (for IsZero)
var _ = time.Time{}