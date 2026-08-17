package store

import (
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"io"
	"dataset-lineage/model"
)

const (
	magic     uint32 = 0x4C494E45 // "LINE"
	headerLen       = 12          // magic(4) + length(4) + checksum(4)
)

type LogEntry struct {
	Seq     uint64                `json:"seq"`
	Op      string                `json:"op"`
	Node    *model.Node           `json:"node,omitempty"`
	Inputs  []string              `json:"inputs,omitempty"`
	Spec    *model.TransformSpec  `json:"spec,omitempty"`
	NodeID  string                `json:"node_id,omitempty"`
	Tag     string                `json:"tag,omitempty"`
}

func marshalEntry(e LogEntry) ([]byte, error) {
	return json.Marshal(e)
}

func unmarshalEntry(data []byte) (LogEntry, error) {
	var e LogEntry
	err := json.Unmarshal(data, &e)
	return e, err
}

func appendEntry(w io.Writer, e LogEntry) error {
	data, err := marshalEntry(e)
	if err != nil {
		return err
	}
	length := uint32(len(data))
	checksum := crc32.ChecksumIEEE(data)

	buf := make([]byte, headerLen+len(data))
	binary.BigEndian.PutUint32(buf[0:4], magic)
	binary.BigEndian.PutUint32(buf[4:8], length)
	binary.BigEndian.PutUint32(buf[8:12], checksum)
	copy(buf[headerLen:], data)

	_, err = w.Write(buf)
	return err
}

func readEntry(r io.Reader) (LogEntry, error) {
	header := make([]byte, headerLen)
	if _, err := io.ReadFull(r, header); err != nil {
		return LogEntry{}, err
	}
	if binary.BigEndian.Uint32(header[0:4]) != magic {
		return LogEntry{}, ErrCorruptLog
	}
	length := binary.BigEndian.Uint32(header[4:8])
	checksum := binary.BigEndian.Uint32(header[8:12])

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return LogEntry{}, err // io.ErrUnexpectedEOF 或 io.EOF
	}
	if crc32.ChecksumIEEE(data) != checksum {
		return LogEntry{}, ErrCorruptLog
	}
	return unmarshalEntry(data)
}