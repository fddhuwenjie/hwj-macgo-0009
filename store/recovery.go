package store

import (
	"io"
)

// LoadLogsFromFile 读取所有日志，遇到损坏尾部则截断并返回有效日志及 nil 错误。
func LoadLogsFromFile(path string) ([]LogEntry, error) {
	fs, err := NewFileStore(path)
	if err != nil {
		return nil, err
	}
	defer fs.Close()
	return fs.LoadLogs()
}

// FuzzDecodeLogEntry 用于模糊测试，输入任意字节序列，尝试解析，不应 panic。
func FuzzDecodeLogEntry(data []byte) int {
	r := &bytesReader{data: data}
	for {
		_, err := readEntry(r)
		if err != nil {
			break
		}
	}
	return 0
}

type bytesReader struct {
	data []byte
	pos  int
}

func (br *bytesReader) Read(p []byte) (int, error) {
	if br.pos >= len(br.data) {
		return 0, io.EOF
	}
	n := copy(p, br.data[br.pos:])
	br.pos += n
	return n, nil
}