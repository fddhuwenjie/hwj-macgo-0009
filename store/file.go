package store

import (
	"io"
	"os"
	"sync"
)

type FileStore struct {
	mu   sync.Mutex
	path string
	file *os.File
}

func NewFileStore(path string) (*FileStore, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &FileStore{path: path, file: f}, nil
}

func (fs *FileStore) AppendLog(e LogEntry) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if err := appendEntry(fs.file, e); err != nil {
		return err
	}
	return fs.file.Sync()
}

func (fs *FileStore) LoadLogs() ([]LogEntry, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	if _, err := fs.file.Seek(0, 0); err != nil {
		return nil, err
	}
	var entries []LogEntry
	var lastValidOffset int64
	for {
		entry, err := readEntry(fs.file)
		if err != nil {
			if err == io.EOF {
				break
			}
			if isTruncationError(err) {
				// 截断至最后完整记录
				if truncateErr := fs.file.Truncate(lastValidOffset); truncateErr != nil {
					return entries, truncateErr
				}
				break
			}
			return entries, err
		}
		entries = append(entries, entry)
		lastValidOffset, _ = fs.file.Seek(0, io.SeekCurrent)
	}
	// 重置文件偏移到末尾，方便后续追加
	_, _ = fs.file.Seek(0, io.SeekEnd)
	return entries, nil
}

func isTruncationError(err error) bool {
	return err == io.ErrUnexpectedEOF || err == ErrCorruptLog
}

func (fs *FileStore) Close() error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return fs.file.Close()
}
