package contracts

import "context"

// StorageEngine is owned by arnav and called by manit TCP broker.
type StorageEngine interface {
	Append(topic string, partition int32, rec EncodedRecord) (offset uint64, err error)
	AppendBatch(topic string, partition int32, recs []EncodedRecord) (baseOffset uint64, err error)
	Read(topic string, partition int32, fromOffset uint64, maxRecords int) ([]EncodedRecord, error)
	LatestOffset(topic string, partition int32) (uint64, error)
	Close() error
}

// TemplateCodec is owned by AI guy and used on produce/read paths.
type TemplateCodec interface {
	Encode(raw RawLogEntry) (EncodedRecord, error)
	Decode(rec EncodedRecord) (RawLogEntry, error)
	GetTemplate(id uint32) (TemplateEntry, error)
	ListTemplates() []TemplateEntry
}

// BrokerClient is owned by manit and used by CLI, benchmarks, and AI exporter.
type BrokerClient interface {
	ProduceBatch(ctx context.Context, batch ProduceBatch) (baseOffset uint64, err error)
	Fetch(ctx context.Context, topic string, partition int32, fromOffset uint64, limit int) ([]EncodedRecord, error)
	Close() error
}

// GroupCoordinator is owned by manit in Phase 2.
type GroupCoordinator interface {
	Join(groupID, consumerID, topic string) (assignedPartitions []int32, err error)
	Heartbeat(groupID, consumerID string) error
	CommitOffset(groupID, topic string, partition int32, offset uint64) error
	CommittedOffset(groupID, topic string, partition int32) (uint64, error)
}