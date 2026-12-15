package contracts

import (
	"fmt"
	"sync"
	"time"
)

// MemoryStorage is a thread-safe in-memory StorageEngine stub for parallel development and tests.
type MemoryStorage struct {
	mu   sync.RWMutex
	logs map[string][]EncodedRecord
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{logs: make(map[string][]EncodedRecord)}
}

func partKey(topic string, partition int32) string {
	return fmt.Sprintf("%s:%d", topic, partition)
}

func (m *MemoryStorage) Append(topic string, partition int32, rec EncodedRecord) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	k := partKey(topic, partition)
	offset := uint64(len(m.logs[k]))
	rec.Offset = offset
	m.logs[k] = append(m.logs[k], rec)
	return offset, nil
}

func (m *MemoryStorage) AppendBatch(topic string, partition int32, recs []EncodedRecord) (uint64, error) {
	if len(recs) == 0 {
		return 0, ErrInvalidBatch
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	k := partKey(topic, partition)
	base := uint64(len(m.logs[k]))
	for i := range recs {
		recs[i].Offset = base + uint64(i)
		m.logs[k] = append(m.logs[k], recs[i])
	}
	return base, nil
}

func (m *MemoryStorage) Read(topic string, partition int32, fromOffset uint64, maxRecords int) ([]EncodedRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	records, ok := m.logs[partKey(topic, partition)]
	if !ok {
		return nil, ErrPartitionNotFound
	}
	if int(fromOffset) > len(records) {
		return nil, ErrOffsetOutOfRange
	}
	end := int(fromOffset) + maxRecords
	if end > len(records) {
		end = len(records)
	}
	out := make([]EncodedRecord, end-int(fromOffset))
	copy(out, records[fromOffset:end])
	return out, nil
}

func (m *MemoryStorage) LatestOffset(topic string, partition int32) (uint64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	records, ok := m.logs[partKey(topic, partition)]
	if !ok {
		return 0, ErrPartitionNotFound
	}
	return uint64(len(records)), nil
}

func (m *MemoryStorage) Close() error { return nil }

// PassthroughCodec is a dummy TemplateCodec stub that stores the raw message as a single variable.
type PassthroughCodec struct {
	created time.Time
}

func NewPassthroughCodec() *PassthroughCodec {
	return &PassthroughCodec{created: time.Now().UTC()}
}

func (p *PassthroughCodec) Encode(raw RawLogEntry) (EncodedRecord, error) {
	return EncodedRecord{
		Timestamp:  raw.Timestamp,
		Level:      raw.Level,
		Service:    raw.Service,
		Host:       raw.Host,
		TraceID:    raw.TraceID,
		TemplateID: 1,
		Variables:  []string{raw.Message},
	}, nil
}

func (p *PassthroughCodec) Decode(rec EncodedRecord) (RawLogEntry, error) {
	if rec.TemplateID != 1 || len(rec.Variables) == 0 {
		return RawLogEntry{}, ErrTemplateNotFound
	}
	return RawLogEntry{
		Timestamp: rec.Timestamp,
		Level:     rec.Level,
		Service:   rec.Service,
		Host:      rec.Host,
		TraceID:   rec.TraceID,
		Message:   rec.Variables[0],
	}, nil
}

func (p *PassthroughCodec) GetTemplate(id uint32) (TemplateEntry, error) {
	if id != 1 {
		return TemplateEntry{}, ErrTemplateNotFound
	}
	return TemplateEntry{ID: 1, Pattern: "<*>", CreatedAt: p.created}, nil
}

func (p *PassthroughCodec) ListTemplates() []TemplateEntry {
	return []TemplateEntry{{ID: 1, Pattern: "<*>", CreatedAt: p.created}}
}