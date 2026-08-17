package store

// Store is the persistence boundary used by the lineage service. Implementations
// must make a successful append durable before returning.
type Store interface {
	AppendLog(LogEntry) error
	LoadLogs() ([]LogEntry, error)
}
