package protocol

// Only the count and activity go in the status broadcast. Paths and removal
// tokens are available solely through the desktop's local socket.
type WorktreeCleanupStatus struct {
	Running bool `json:"running"`
	Count   int  `json:"count"`
}

type WorktreeCandidate struct {
	Token   string `json:"token"`
	Path    string `json:"path"`
	Title   string `json:"title"`
	Project string `json:"project"`
	Reason  string `json:"reason"`
	Bytes   int64  `json:"bytes,omitempty"`
}

type WorktreeCleanupData struct {
	Running bool                `json:"running"`
	Items   []WorktreeCandidate `json:"items"`
	Error   string              `json:"error,omitempty"`
}
