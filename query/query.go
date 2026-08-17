package query

import (
	"dataset-lineage/lineage"
	"dataset-lineage/model"
)

type Querier struct {
	svc *lineage.Service
}

func NewQuerier(svc *lineage.Service) *Querier {
	return &Querier{svc: svc}
}

func (q *Querier) Impact(nodeID string) ([]*model.Node, error) {
	return q.svc.Impact(nodeID)
}

func (q *Querier) Ancestors(nodeID string) ([]*model.Node, error) {
	return q.svc.Ancestors(nodeID)
}

func (q *Querier) TopologicalOrder() ([]*model.Node, error) {
	return q.svc.TopologicalOrder()
}
