package contracts

import "time"

//used so filtering is instant
type LogLevel uint8

const (
	LogLevelNone LogLevel = iota
	LogLevelDebug
	LogLevelInfo
	LogLevelWarn
	LogLevelError
	LogLevelFatal
)

// Req for phase 2 ignore for phase 1
type AckMode uint8

const (
	AckNone   AckMode = iota //fire and forget
	AckLeader                //written to leader disk
	AckAll                   //only commits after all nodes ack
)

// What each entry looks like
type RawLogEntry struct {
	Timestamp int64 `json:"timestamp"`
	Level     LogLevel
	Service   string            `json:"service"`            //which service called it like payment service or login
	Host      string            `json:"host"`               //host eg which pod or node it belongs to its id
	Env       string            `json:"env,omitempty"`      //prod or live
	TraceID   string            `json:"trace_id,omitempty"` // Optional distributed request correlation ID
	Message   string            `json:"message"`
	Attr      map[string]string //extra metadata optional
}

//helpful in batching and putting them in a single TCP frame
type ProduceBatch struct {
	Topic     string        `json:"topic"`
	Partition int32         `json:"partition"`
	Ack       AckMode       `json:"ack"`
	Entries   []RawLogEntry `json:"entries"`
}

// EncodedRecord is the compressed on-disk and wire representation produced by compression parser

type EncodedRecord struct {
	Offset     uint64   `json:"offset"`             // Monotonic per-partition offset assigned by M1
	Timestamp  int64    `json:"timestamp"`          // Preserved uncompressed for time-range scans
	Level      LogLevel `json:"level"`              // Preserved uncompressed for fast ERROR/WARN filtering
	Service    string   `json:"service"`            // Preserved for service-scoped search & AI grouping
	Host       string   `json:"host"`               // Preserved to isolate single-node crashes/anomalies
	TraceID    string   `json:"trace_id,omitempty"` // Preserved for cross-service incident tracing
	TemplateID uint32   `json:"template_id"`        // for e.g.  "User <*> failed login from <*>"
	Variables  []string `json:"variables"`          // Extracted values: ["42", "10.0.0.5"]
}

//helps to convert encoded record back to raw log entry
type TemplateEntry struct {
	ID        uint32    `json:"id"`
	Pattern   string    `json:"pattern"`
	CreatedAt time.Time `json:"created_at"`
}

// PartitionMeta tracks cluster ownership and replication state
type PartitionMeta struct {
	Topic         string   `json:"topic"`
	Partition     int32    `json:"partition"`
	LeaderID      string   `json:"leader_id"`
	LeaderEpoch   uint64   `json:"leader_epoch"`
	ISR           []string `json:"isr"`            // In-Sync Replica broker IDs
	HighWatermark uint64   `json:"high_watermark"` // Highest committed offset seen
}

// AnomalyAlert for ai worker plan
type AnomalyAlert struct {
	ID            string    `json:"id"`
	DetectedAt    time.Time `json:"detected_at"`
	Topic         string    `json:"topic"`
	Service       string    `json:"service"`
	Host          string    `json:"host,omitempty"`
	Severity      LogLevel  `json:"severity"` // WARN / ERROR / FATAL
	Score         float64   `json:"score"`    // Normalized 0.0 to 1.0
	Reason        string    `json:"reason"`   // e.g. "Template #17 error burst (6.2x baseline)"
	TemplateID    uint32    `json:"template_id"`
	SampleMessage string    `json:"sample_message"` // Losslessly reconstructed example log line
}
