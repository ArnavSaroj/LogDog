package contracts

import "errors"

var (
	ErrTopicNotFound     = errors.New("Topic not found")
	ErrPartitionNotFound = errors.New("Partition not found")
	ErrOffsetOutOfRange  = errors.New("Offsets out of range")
	ErrCorruptRecord     = errors.New("Corrupt record checksum")
	ErrInvalidBatch      = errors.New("Produce batch is invalid or empty ")
	ErrNotLeader         = errors.New("Broker is not partition leader")
	ErrTemplateNotFound  = errors.New("Template id not found ")
	ErrQuorumUnavailable = errors.New("insufficient in-sync replicas for acks=all")
	ErrGroupNotFound     = errors.New("consumer group not found")
)



