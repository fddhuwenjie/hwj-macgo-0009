package model

import (
	"fmt"
	"strconv"
	"strings"
)

func (s *State) NewID(prefix string) string {
	id := fmt.Sprintf("%s-%06d", prefix, s.NextID)
	s.NextID++
	return id
}

// MaxNodeIDNumber returns the largest numeric suffix among the node IDs
// currently held by the state. Node IDs are produced by NewID in the form
// "<prefix>-<number>"; IDs that do not follow that shape are ignored. It
// returns 0 when no node carries a parseable suffix.
func (s *State) MaxNodeIDNumber() uint64 {
	var max uint64
	for id := range s.Nodes {
		if n, ok := idNumber(id); ok && n > max {
			max = n
		}
	}
	return max
}

// idNumber extracts the numeric suffix from an identifier produced by NewID
// (formatted "<prefix>-<number>"). It reports ok=false when the suffix is
// absent or is not a non-negative base-10 integer, so callers can safely
// ignore IDs that do not follow the generated format.
func idNumber(id string) (n uint64, ok bool) {
	idx := strings.LastIndex(id, "-")
	if idx < 0 || idx == len(id)-1 {
		return 0, false
	}
	v, err := strconv.ParseUint(id[idx+1:], 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
