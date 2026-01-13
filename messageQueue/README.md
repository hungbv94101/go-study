# Message Queue Demo

Demo về Message Queue patterns với Go, bao gồm:

## 1. In-Memory Message Queue (Go Channels)
**File: `main.go`**

### Features:
- ✅ Multiple topics
- ✅ Multiple producers/consumers 
- ✅ Buffer management
- ✅ Thread-safe operations

### Chạy:
```bash
go run main.go
```

### Output:
```
🚀 Message Queue Demo Starting...
✅ Topic 'orders' created with buffer size 10
📨 Message published to topic 'orders': Order for iPhone 15 #1
📦 Consumer OrderProcessor-1 received: [orders] Order for iPhone 15 #1
```

## 2. Redis Pub/Sub Message Queue
**File: `redis_demo.go`**

### Prerequisites:
```bash
# Install Redis (macOS)
brew install redis

# Start Redis server
redis-server

# Or start as service
brew services start redis
```

### Features:
- ✅ Redis pub/sub pattern
- ✅ Multiple channels
- ✅ Multiple subscribers
- ✅ Persistent messaging

### Chạy:
```bash
go run redis_demo.go
```

## 3. Message Queue Patterns

### Publisher-Subscriber Pattern:
```
Producer → Topic → Consumer1
              ↘ → Consumer2
              ↘ → Consumer3
```

### Competing Consumers Pattern:
```
Producer → Queue → Consumer1 (takes msg1)
              ↘ → Consumer2 (takes msg2)  
              ↘ → Consumer3 (takes msg3)
```

## Use Cases:

### 1. **Order Processing**
- Producer: Web API nhận order
- Consumer: Payment service, Inventory service
- Pattern: Competing consumers

### 2. **Notifications**  
- Producer: User actions
- Consumer: Email service, SMS service, Push notification
- Pattern: Pub/Sub

### 3. **Analytics**
- Producer: User events
- Consumer: Analytics engine, Reporting service
- Pattern: Pub/Sub

## Code Structure:

```
messageQueue/
├── main.go           # In-memory queue với Go channels
├── redis_demo.go     # Redis pub/sub demo
├── go.mod           # Dependencies
├── go.sum           # Dependency checksums
└── README.md        # Hướng dẫn này
```

## Testing:

### Test In-Memory Queue:
```bash
cd /Users/hungbv/Documents/go-study/messageQueue
go run main.go
```

### Test Redis Queue:
```bash
# Terminal 1: Start Redis
redis-server

# Terminal 2: Run demo
go run redis_demo.go
```

## Performance:
- **In-Memory**: Rất nhanh, mất data khi restart
- **Redis**: Tốt, persistent, có thể cluster