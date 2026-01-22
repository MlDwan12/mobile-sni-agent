package sni

type ScanRequest struct {
	IP        string `json:"ip"`
	SNI       string `json:"sni"`
	TimeoutMs int    `json:"timeoutMs"`
}

type ScanResponse struct {
	OK        bool  `json:"ok"`
	LatencyMs int64 `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}
