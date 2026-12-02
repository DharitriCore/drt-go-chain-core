package transaction

import "github.com/DharitriCore/drt-go-chain-core/data"

// GetLogHandler returns the log pointer
func (l *LogData) GetLogHandler() data.LogHandler {
	return l.Log
}
