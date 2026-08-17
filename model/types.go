package model

import "time"

type NodeType string

const (
	NodeTypeSourceFragment   NodeType = "source_fragment"
	NodeTypeSnapshot        NodeType = "snapshot"
	NodeTypeTransformResult NodeType = "transform_result"
)

type Node struct {
	ID        string            `json:"id"`
	Type      NodeType          `json:"type"`
	Data      []byte            `json:"data,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type TransformSpec struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
}

type ReleaseTag struct {
	Tag       string    `json:"tag"`
	NodeID    string    `json:"node_id"`
	CreatedAt time.Time `json:"created_at"`
}

type State struct {
	Nodes  map[string]*Node        `json:"nodes"`
	Edges  []Edge                  `json:"edges"`
	Tags   map[string]string       `json:"tags"` // tag -> nodeID
	NextID uint64                  `json:"next_id"`
}

func NewState() *State {
	return &State{
		Nodes:  make(map[string]*Node),
		Edges:  []Edge{},
		Tags:   make(map[string]string),
		NextID: 1,
	}
}
