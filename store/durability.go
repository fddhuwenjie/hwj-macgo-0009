package store

import (
	"io"
)

// AppendLogDurable 追加日志并调用 Sync 确保落盘。
func (fs *FileStore) AppendLogDurable(e LogEntry) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if err := appendEntry(fs.file, e); err != nil {
		return err
	}
	return fs.file.Sync()
}

// Sync 强制将文件缓冲区写入磁盘。
func (fs *FileStore) Sync() error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return fs.file.Sync()
}

// RecoveryInfo 返回日志文件的当前大小和最后有效偏移。
// 用于监控和恢复诊断。
func (fs *FileStore) RecoveryInfo() (fileSize int64, lastValidOffset int64, err error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	info, err := fs.file.Stat()
	if err != nil {
		return 0, 0, err
	}
	fileSize = info.Size()
	// 扫描日志找到最后完整记录的结束偏移
	cur, err := fs.file.Seek(0, io.SeekStart)
	if err != nil {
		return fileSize, 0, err
	}
	defer fs.file.Seek(cur, io.SeekStart) // 恢复位置
	lastValidOffset = 0
	for {
		offsetBeforeRead := lastValidOffset
		entry, err := readEntry(fs.file)
		if err != nil {
			if err == io.EOF || isTruncationError(err) {
				lastValidOffset = offsetBeforeRead
				break
			}
			return fileSize, 0, err
		}
		_ = entry
		// 读取成功，更新偏移
		curOffset, _ := fs.file.Seek(0, io.SeekCurrent)
		lastValidOffset = curOffset
	}
	return fileSize, lastValidOffset, nil
}
