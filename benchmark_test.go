package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"testing"
	"time"
)

// Benchmark for crypto operations
func BenchmarkEncryptDecrypt(b *testing.B) {
	key := newEncryptionKey()
	data := make([]byte, 8*1024*1024) // 8MB
	rand.Read(data)
	
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		var encrypted bytes.Buffer
		if _, err := copyEncrypt(key, bytes.NewReader(data), &encrypted); err != nil {
			b.Fatal(err)
		}
		
		if _, err := copyDecrypt(key, bytes.NewReader(encrypted.Bytes()), io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark for CAS path transformation
func BenchmarkCASPathTransform(b *testing.B) {
	keys := make([]string, 1000)
	for i := range keys {
		keys[i] = fmt.Sprintf("test_key_%d", i)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := keys[i%len(keys)]
		_ = CASPathTransformFunc(key)
	}
}

// Benchmark for store operations
func BenchmarkStoreOperations(b *testing.B) {
	s := newTestStore()
	defer s.Clear()
	
	id := generateID()
	data := make([]byte, 1024*1024) // 1MB
	rand.Read(data)
	
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench_key_%d", i)
		
		// Write
		_, err := s.Write(id, key, bytes.NewReader(data))
		if err != nil {
			b.Fatal(err)
		}
		
		// Read
		_, r, err := s.Read(id, key)
		if err != nil {
			b.Fatal(err)
		}
		io.Copy(io.Discard, r)
		
		// Delete
		if err := s.Delete(id, key); err != nil {
			b.Fatal(err)
		}
	}
}

func newTestStore() *Store {
	return NewStore(StoreOpts{
		Root:              "benchmark_test",
		PathTransformFunc: CASPathTransformFunc,
	})
}

// Test for measuring actual network performance
func TestNetworkPerformance(t *testing.T) {
	// This test will help us get real network metrics
	if testing.Short() {
		t.Skip("skipping network performance test in short mode")
	}

	// Create 3-node cluster like in main
	s1 := makeServer(":3100", "")
	s2 := makeServer(":3200", "")  
	s3 := makeServer(":3300", ":3100", ":3200")

	// Start servers
	go func() { s1.Start() }()
	time.Sleep(500 * time.Millisecond)
	go func() { s2.Start() }()
	time.Sleep(1500 * time.Millisecond)
	go func() { s3.Start() }()
	time.Sleep(2 * time.Second)

	defer func() {
		s1.Stop()
		s2.Stop() 
		s3.Stop()
	}()

	// Test different file sizes and measure performance
	testSizes := []int{
		256 * 1024,      // 256KB
		1 * 1024 * 1024, // 1MB  
		10 * 1024 * 1024, // 10MB
		50 * 1024 * 1024, // 50MB
	}

	for _, size := range testSizes {
		t.Run(fmt.Sprintf("Size_%dMB", size/(1024*1024)), func(t *testing.T) {
			data := make([]byte, size)
			rand.Read(data)
			
			key := fmt.Sprintf("perf_test_%d", size)
			
			// Measure store time
			start := time.Now()
			if err := s3.Store(key, bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
			storeTime := time.Since(start)
			
			// Delete local copy
			if err := s3.store.Delete(s3.ID, key); err != nil {
				t.Fatal(err)
			}
			
			// Measure network retrieval time
			start = time.Now()
			r, err := s3.Get(key)
			if err != nil {
				t.Fatal(err)
			}
			
			retrieved, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			retrieveTime := time.Since(start)
			
			// Calculate throughput
			sizeMB := float64(size) / (1024 * 1024)
			storeMBps := sizeMB / storeTime.Seconds()
			retrieveMBps := sizeMB / retrieveTime.Seconds()
			
			t.Logf("Size: %.1fMB", sizeMB)
			t.Logf("Store: %.2f MB/s (%.2fms)", storeMBps, float64(storeTime.Milliseconds()))
			t.Logf("Retrieve: %.2f MB/s (%.2fms)", retrieveMBps, float64(retrieveTime.Milliseconds()))
			t.Logf("Data integrity: %v", len(retrieved) == size)
		})
	}
}

// Test concurrent operations
func TestConcurrentOperations(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping concurrent test in short mode") 
	}

	s1 := makeServer(":3400", "")
	s2 := makeServer(":3500", "")
	s3 := makeServer(":3600", ":3400", ":3500")

	go func() { s1.Start() }()
	time.Sleep(500 * time.Millisecond)
	go func() { s2.Start() }() 
	time.Sleep(1500 * time.Millisecond)
	go func() { s3.Start() }()
	time.Sleep(2 * time.Second)

	defer func() {
		s1.Stop()
		s2.Stop()
		s3.Stop()
	}()

	concurrency := 10
	fileSize := 1024 * 1024 // 1MB
	
	start := time.Now()
	
	// Launch concurrent operations
	done := make(chan bool, concurrency)
	for i := 0; i < concurrency; i++ {
		go func(id int) {
			defer func() { done <- true }()
			
			data := make([]byte, fileSize)
			rand.Read(data)
			
			key := fmt.Sprintf("concurrent_test_%d", id)
			
			if err := s3.Store(key, bytes.NewReader(data)); err != nil {
				t.Errorf("Store error: %v", err)
				return
			}
			
			// Delete and retrieve to test network
			s3.store.Delete(s3.ID, key)
			
			r, err := s3.Get(key)
			if err != nil {
				t.Errorf("Get error: %v", err)
				return
			}
			
			io.Copy(io.Discard, r)
		}(i)
	}
	
	// Wait for all operations to complete
	for i := 0; i < concurrency; i++ {
		<-done
	}
	
	totalTime := time.Since(start)
	totalMB := float64(concurrency * fileSize) / (1024 * 1024)
	throughput := totalMB / totalTime.Seconds()
	
	t.Logf("Concurrent operations: %d", concurrency)
	t.Logf("Total data: %.1f MB", totalMB)
	t.Logf("Total time: %.2f seconds", totalTime.Seconds())
	t.Logf("Aggregate throughput: %.2f MB/s", throughput)
}