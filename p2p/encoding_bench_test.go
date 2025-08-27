package p2p

import (
	"bytes"
	"crypto/rand"
	"encoding/gob"
	"testing"
)

// Benchmark for decoder performance
func BenchmarkDefaultDecoder(b *testing.B) {
	decoder := DefaultDecoder{}

	// Create test payload
	payload := make([]byte, 4*1024*1024) // 4MB
	rand.Read(payload)

	// Create message with IncomingMessage prefix
	msg := bytes.NewBuffer(nil)
	msg.WriteByte(IncomingMessage)
	msg.Write(payload)

	b.SetBytes(int64(len(payload)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rpc := &RPC{}
		reader := bytes.NewReader(msg.Bytes())
		if err := decoder.Decode(reader, rpc); err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark for GOB decoder
func BenchmarkGOBDecoder(b *testing.B) {
	decoder := GOBDecoder{}

	// Create test RPC message
	testRPC := RPC{
		From:    "test_peer",
		Payload: make([]byte, 1024*1024), // 1MB
	}
	rand.Read(testRPC.Payload)

	// Encode it first using gob encoder directly
	var encoded bytes.Buffer
	enc := gob.NewEncoder(&encoded)
	if err := enc.Encode(&testRPC); err != nil {
		b.Fatal(err)
	}

	b.SetBytes(int64(len(testRPC.Payload)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rpc := &RPC{}
		reader := bytes.NewReader(encoded.Bytes())
		if err := decoder.Decode(reader, rpc); err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark stream handling performance
func BenchmarkStreamDecoding(b *testing.B) {
	decoder := DefaultDecoder{}

	// Create stream message
	streamSize := 10 * 1024 * 1024 // 10MB stream
	msg := bytes.NewBuffer(nil)
	msg.WriteByte(IncomingStream)

	// Add stream data
	streamData := make([]byte, streamSize)
	rand.Read(streamData)
	msg.Write(streamData)

	b.SetBytes(int64(streamSize))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rpc := &RPC{}
		reader := bytes.NewReader(msg.Bytes())
		if err := decoder.Decode(reader, rpc); err != nil {
			b.Fatal(err)
		}

		if !rpc.Stream {
			b.Fatal("Expected stream message")
		}
	}
}
