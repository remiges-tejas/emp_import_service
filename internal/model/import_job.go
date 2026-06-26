package model

type ImportJob struct {
	ID        string `json:"id"`
	Status    string `json:"status"` // queued | processing | completed | failed
	Total     int    `json:"total"`
	Processed int    `json:"processed"`
	Failed    int    `json:"failed"`
	Error     string `json:"error,omitempty"`
	FilePath  string `json:"-"` // persisted in DB, never exposed in API responses
}
