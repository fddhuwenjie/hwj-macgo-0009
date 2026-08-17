package model

import "fmt"

func (s *State) NewID(prefix string) string {
	id := fmt.Sprintf("%s-%06d", prefix, s.NextID)
	s.NextID++
	return id
}
