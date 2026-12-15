package contracts_test

import (
	"github.com/ArnavSaroj/LogDog/pkg/contracts"
	"errors"
	"testing"
	"time"
)

func RunStorageEngineContract(t *testing.T, store contracts.StorageEngine) {
	t.Helper()
	now := time.Now().UTC().UnixNano()

	// 1. Single append starts at offset 0
	off0, err := store.Append("app-logs", 0, contracts.EncodedRecord{
		Timestamp:  now,
		Level:      contracts.LogLevelInfo,
		Service:    "auth",
		Host:       "pod-1",
		TemplateID: 1,
		Variables:  []string{"42"},
	})
	if err != nil || off0 != 0 {
		t.Fatalf("expected offset 0, got %d (err=%v)", off0, err)
	}

	// 2. Batch append assigns monotonic offsets 1, 2
	base, err := store.AppendBatch("app-logs", 0, []contracts.EncodedRecord{
		{Timestamp: now + 1, Level: contracts.LogLevelWarn, Service: "auth", Host: "pod-1", TemplateID: 1, Variables: []string{"43"}},
		{Timestamp: now + 2, Level: contracts.LogLevelError, Service: "auth", Host: "pod-1", TemplateID: 2, Variables: []string{"timeout"}},
	})
	if err != nil || base != 1 {
		t.Fatalf("expected baseOffset 1, got %d (err=%v)", base, err)
	}

	// 3. Read from middle offset returns exact slice
	recs, err := store.Read("app-logs", 0, 1, 10)
	if err != nil || len(recs) != 2 || recs[0].Offset != 1 || recs[1].Offset != 2 {
		t.Fatalf("unexpected read result: len=%d err=%v", len(recs), err)
	}

	// 4. Out-of-range offset returns sentinel error
	_, err = store.Read("app-logs", 0, 999, 10)
	if !errors.Is(err, contracts.ErrOffsetOutOfRange) {
		t.Fatalf("expected ErrOffsetOutOfRange, got %v", err)
	}
}

func RunTemplateCodecContract(t *testing.T, codec contracts.TemplateCodec) {
	t.Helper()
	samples := []contracts.RawLogEntry{
		{Timestamp: 1001, Level: contracts.LogLevelInfo, Service: "auth", Host: "pod-1", Message: "User 123 logged in from 10.0.0.5"},
		{Timestamp: 1002, Level: contracts.LogLevelInfo, Service: "auth", Host: "pod-1", Message: "User 987 logged in from 10.0.0.9"},
		{Timestamp: 1003, Level: contracts.LogLevelError, Service: "db", Host: "node-2", TraceID: "tr-99", Message: "Connection timeout after 5000ms"},
	}

	var encoded []contracts.EncodedRecord
	for _, s := range samples {
		enc, err := codec.Encode(s)
		if err != nil {
			t.Fatalf("Encode failed: %v", err)
		}
		dec, err := codec.Decode(enc)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}
		if dec.Message != s.Message || dec.Level != s.Level || dec.Service != s.Service || dec.Host != s.Host || dec.TraceID != s.TraceID {
			t.Fatalf("lossless round-trip mismatch:\ngot:  %+v\nwant: %+v", dec, s)
		}
		encoded = append(encoded, enc)
	}

	// Similar log lines must share the same TemplateID
	if encoded[0].TemplateID != encoded[1].TemplateID {
		t.Fatalf("expected matching template IDs for similar logs, got %d vs %d", encoded[0].TemplateID, encoded[1].TemplateID)
	}
}

func TestMemoryStorageContract(t *testing.T) {
	store := contracts.NewMemoryStorage()
	defer store.Close()
	RunStorageEngineContract(t, store)
}

func TestPassthroughCodecContract(t *testing.T) {
	RunTemplateCodecContract(t, contracts.NewPassthroughCodec())
}