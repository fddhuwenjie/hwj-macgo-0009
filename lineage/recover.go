package lineage

import (
	"dataset-lineage/model"
	"dataset-lineage/store"
)

// rebuildStateFromLogs reconstructs in-memory state from the durable append
// log. It is shared by service startup (NewLineageService) and the recovery
// path taken after a failed append (recoverFromLogs), so the in-memory state
// always mirrors what is durably persisted.
//
// After replaying the entries it restores the ID counter (state.NextID) so
// that subsequently allocated IDs never collide with nodes recovered from the
// log — including nodes that were later revoked, whose original allocation is
// still recorded in the log's Seq field. See restoreIDCounter.
func rebuildStateFromLogs(st store.Store) (*model.State, error) {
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
	restoreIDCounter(state, entries)
	return state, nil
}

// restoreIDCounter advances state.NextID past every ID ever observed in the
// log, so the next allocated ID is strictly greater and cannot collide with
// recovered lineage.
//
// For node-creating entries (register_source, create_snapshot,
// create_transform) the Seq field holds the number that was allocated to that
// node. For non-node entries (publish, revoke) Seq holds the value of NextID
// at the time — one past the highest allocation then. Taking the maximum
// across all entries therefore covers every ID ever allocated, including
// revoked nodes no longer present in the state. The numeric suffixes of node
// IDs currently in the state are folded in as a defensive floor for entries
// lacking a usable Seq.
func restoreIDCounter(state *model.State, entries []store.LogEntry) {
	var high uint64
	for _, e := range entries {
		if e.Seq > high {
			high = e.Seq
		}
	}
	if nodeHigh := state.MaxNodeIDNumber(); nodeHigh > high {
		high = nodeHigh
	}
	if next := high + 1; next > state.NextID {
		state.NextID = next
	}
}
