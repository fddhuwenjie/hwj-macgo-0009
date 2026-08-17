package store_test

import (
	"testing"
	"dataset-lineage/store"
)

func FuzzDecodeLogEntry(f *testing.F) {
	f.Add([]byte{0x4C, 0x49, 0x4E, 0x45, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		store.FuzzDecodeLogEntry(data)
	})
}
