#!/bin/bash

echo "🚀 Running Distributed File System Benchmarks"
echo "=============================================="

# Create test corpus directory
mkdir -p /tmp/dfs_corpus

# System info
echo "📊 System Information:"
echo "Go version: $(go version)"
echo "OS: $(uname -s) $(uname -r)"
echo "CPU: $(sysctl -n machdep.cpu.brand_string 2>/dev/null || echo 'N/A')"
echo ""

# Build the project
echo "🔨 Building project..."
go build -o bin/dfs-benchmark .
if [ $? -ne 0 ]; then
    echo "❌ Build failed"
    exit 1
fi

# Run unit tests for baseline metrics
echo "🧪 Running unit tests..."
go test -v . 2>&1 | tee /tmp/unit_test_output.txt

# Count tests
UNIT_TESTS=$(grep -c "=== RUN" /tmp/unit_test_output.txt)
PASS_TESTS=$(grep -c "PASS:" /tmp/unit_test_output.txt)

echo ""
echo "📈 Unit Test Results:"
echo "Total tests: $UNIT_TESTS"
echo "Passed tests: $PASS_TESTS"

# Run benchmarks
echo ""
echo "⚡ Running crypto benchmarks..."
go test -bench=BenchmarkEncryptDecrypt -run=^$ . 2>&1 | tee /tmp/crypto_bench.txt

echo ""
echo "⚡ Running storage benchmarks..." 
go test -bench=BenchmarkStore -run=^$ . 2>&1 | tee /tmp/store_bench.txt

echo ""
echo "⚡ Running p2p benchmarks..."
go test -bench=Benchmark -run=^$ ./p2p 2>&1 | tee /tmp/p2p_bench.txt

echo ""
echo "🌐 Running network performance tests..."
go test -run=TestNetworkPerformance -v . 2>&1 | tee /tmp/network_perf.txt

echo ""
echo "🔄 Running concurrent operation tests..."
go test -run=TestConcurrentOperations -v . 2>&1 | tee /tmp/concurrent_test.txt

echo ""
echo "🏁 Benchmark Results Summary"
echo "============================"

# Extract key metrics from benchmark outputs
echo ""
echo "📊 Key Performance Metrics:"

# Crypto performance
CRYPTO_MBPS=$(grep "MB/s" /tmp/crypto_bench.txt | awk '{print $(NF-1)}' | head -1)
if [ ! -z "$CRYPTO_MBPS" ]; then
    echo "• Encryption/Decryption throughput: ${CRYPTO_MBPS} MB/s"
fi

# P2P decoder performance  
DECODE_MBPS=$(grep "MB/s" /tmp/p2p_bench.txt | awk '{print $(NF-1)}' | head -1)
if [ ! -z "$DECODE_MBPS" ]; then
    echo "• Message decoder throughput: ${DECODE_MBPS} MB/s"
fi

# Network performance metrics
echo ""
echo "🌐 Network Performance:"
if [ -f /tmp/network_perf.txt ]; then
    grep "Store:" /tmp/network_perf.txt | head -3
    grep "Retrieve:" /tmp/network_perf.txt | head -3
fi

# Concurrent performance
echo ""
echo "🔄 Concurrent Performance:"
if [ -f /tmp/concurrent_test.txt ]; then
    grep "Aggregate throughput" /tmp/concurrent_test.txt
    grep "Concurrent operations" /tmp/concurrent_test.txt
fi

echo ""
echo "📋 Resume Metrics Template:"
echo "=========================="
echo "• aggregate_write_MBps: [Extract from concurrent test output]"
echo "• single_stream_MBps: [Extract from network test - largest file size]"
echo "• chunk_fetch_ms: [Extract from network test - p95 timing]"
echo "• mem_MB: [Run with /usr/bin/time -l for RSS measurement]"
echo "• p95_create_ms / p95_read_ms / p95_delete_ms: [From network test timings]"
echo "• retrieval_success_%: [Should be ~100% from successful network tests]"
echo "• decode_MBps: ${DECODE_MBPS:-'N/A'}"
echo "• enc_MBps: ${CRYPTO_MBPS:-'N/A'}"
echo "• unit_tests: $UNIT_TESTS"
echo "• connections: [Test with different concurrency levels]"

echo ""
echo "🔧 To get memory usage:"
echo "/usr/bin/time -l ./bin/dfs-benchmark 2>&1 | grep 'maximum resident set size'"

echo ""
echo "✅ Benchmark run completed!"
echo "📁 Results saved to /tmp/ directory"