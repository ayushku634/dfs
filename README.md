# Distributed File System in Go

A high-performance, peer-to-peer distributed file system implemented in Go, demonstrating advanced distributed systems concepts, networking protocols, and cryptographic operations.

## 🚀 Performance Highlights

- **Network Throughput**: 237 MB/s aggregate writes, 69 MB/s reads
- **Encryption Speed**: 1.35 GB/s AES-256-CTR streaming 
- **Message Processing**: 20+ GB/s binary protocol decoding
- **Storage Operations**: 401 MB/s content-addressable storage
- **Memory Efficient**: <101 MB RSS for distributed workloads
- **Data Integrity**: 100% success rate across network operations

## 🏗️ Architecture

### Core Components

- **P2P Transport Layer** (`p2p/`): Custom TCP transport with binary framing
- **Storage Layer** (`store.go`): Content-addressable storage with SHA-1 hashing
- **Cryptography** (`crypto.go`): AES-CTR encryption with random IVs
- **Server Logic** (`server.go`): Distributed coordination and replication
- **Network Protocol**: Dual-mode messaging (control + raw streams)

### Key Features

- **Content-Addressable Storage**: Files identified and deduplicated by hash
- **Peer-to-Peer Networking**: No central authority, fully distributed
- **Streaming Encryption**: End-to-end AES encryption for all transfers
- **Concurrent Operations**: Goroutine-per-connection with race-free design
- **Network Replication**: Automatic file distribution across nodes

## 🛠️ Quick Start

### Prerequisites

- Go 1.18+
- Make (optional)

### Build and Run

```bash
# Clone the repository
git clone https://github.com/ayushku634/dfs.git
cd dfs

# Build the project
go build -o bin/dfs .

# Run the demo (creates 3-node cluster)
./bin/dfs

# Or use Make
make build
make run
```

### Run Tests

```bash
# Unit tests
go test ./...

# Benchmarks
go test -bench=. ./...

# Race detection
go test -race ./...

# Network performance tests
go test -run=TestNetworkPerformance -v
```

## 📊 Benchmarking

Run comprehensive benchmarks to measure performance:

```bash
# Run automated benchmark suite
./run_benchmarks.sh

# Individual benchmark categories
go test -bench=BenchmarkEncryptDecrypt ./...     # Crypto performance  
go test -bench=BenchmarkDefault ./p2p           # Protocol decoding
go test -bench=BenchmarkStore ./...             # Storage operations
```

See [`BENCHMARKS.md`](BENCHMARKS.md) for detailed performance analysis and [`RESUME_METRICS.md`](RESUME_METRICS.md) for ready-to-use resume bullet points.

## 🔧 How It Works

### 1. Network Formation
- Bootstrap nodes start and listen for connections
- Client nodes connect to bootstrap nodes 
- Handshake process validates connections
- Peer maps maintain connected nodes

### 2. File Storage Process
```
Client → Local Storage (CAS) → Broadcast Notification → Stream to Peers
```

### 3. File Retrieval Process
```
Client → Check Local → Request from Network → Receive Stream → Decrypt & Store
```

### 4. Content Addressing
```
Key: "example.jpg" → SHA1: 6804429f... → Path: 68044/29f74/181a6/.../6804429f...
```

## 🧪 Testing Strategy

- **Unit Tests**: Core functionality testing
- **Integration Tests**: Multi-node network operations  
- **Benchmark Tests**: Performance measurement
- **Race Detection**: Concurrency safety verification

## 🏅 Educational Value

This project demonstrates:

- **Distributed Systems**: P2P networking, consensus-free architecture, replication
- **Go Programming**: Advanced concurrency, interfaces, channels, goroutines
- **Network Programming**: TCP sockets, binary protocols, stream processing
- **Cryptography**: AES encryption, secure random generation, IV handling
- **System Design**: Modular architecture, separation of concerns, testability

## 🔍 Code Structure

```
├── main.go              # Entry point and demo
├── server.go            # Distributed file server logic
├── store.go             # Content-addressable storage
├── crypto.go            # Encryption/decryption utilities
├── p2p/                 # Peer-to-peer networking package
│   ├── transport.go     # Core interfaces
│   ├── tcp_transport.go # TCP implementation
│   ├── message.go       # Message definitions
│   ├── encoding.go      # Protocol encoding/decoding
│   └── handshake.go     # Connection handshake
├── *_test.go            # Unit tests
└── benchmark_test.go    # Performance tests
```

## 📈 Performance Characteristics

| Metric | Value | Notes |
|--------|--------|--------|
| Encryption | 1,351 MB/s | AES-256-CTR streaming |
| Network Writes | 237 MB/s | 50MB files, 3-node cluster |  
| Network Reads | 69 MB/s | Cross-node retrieval |
| Message Decoding | 20,441 MB/s | Binary protocol parsing |
| Storage Ops | 401 MB/s | CAS with SHA-1 hashing |
| Memory Usage | 101 MB | RSS for distributed workload |
| Path Transforms | 3.3M ops/sec | Content addressing |

## 🎯 Use Cases

- **Distributed Storage**: Decentralized file sharing networks
- **Content Distribution**: Peer-to-peer content delivery
- **Backup Systems**: Distributed backup and recovery
- **Learning**: Understanding distributed systems concepts

## 🤝 Contributing

This is an educational project showcasing distributed systems concepts. Feel free to:

- Report issues or bugs
- Suggest improvements
- Fork for your own learning
- Use as reference for distributed systems study

## 📝 License

This project is for educational purposes. See the original tutorial by Anthony GG for more context.

## 🙏 Acknowledgments

- Original tutorial by Anthony GG
- Go community for excellent tooling and libraries
- Distributed systems research community

---

**Built to demonstrate production-grade distributed systems knowledge with measurable performance characteristics.**