package git

import "time"

type CommitInfo struct {
	Hash      string
	Author    string
	Message   string
	Branch    string
	Timestamp time.Time
	Parents   []string
}
