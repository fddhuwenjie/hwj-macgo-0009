package model

import "fmt"

func (s *State) NewID(prefix string) string {
	id := fmt.Sprintf("%s-%06d", prefix, s.NextID)
	s.NextID++
	return id
}

// ObserveCreatedSequence advances the allocator while replaying a persisted
// node-creation entry. Non-creation entries do not reserve entity IDs.
func (s *State) ObserveCreatedSequence(sequence uint64) {
	if sequence >= s.NextID {
		s.NextID = sequence + 1
	}
}
