# 📚 Go Study - Học Go từ cơ bản đến nâng cao

Repository này chứa các demo và ví dụ về các concepts, patterns và technologies quan trọng trong Go programming.

## 📑 Mục lục

- [Design Patterns](#-design-patterns)
- [Concurrency Patterns](#-concurrency-patterns)
- [Message Queue & Messaging](#-message-queue--messaging)
- [Database & Search](#-database--search)
- [API Development](#-api-development)
- [AI & Machine Learning](#-ai--machine-learning)
- [Architecture Patterns](#-architecture-patterns)

---

## 🎨 Design Patterns

### 1. Factory Method Pattern
**Thư mục:** [`factoryMethodParttern/`](factoryMethodParttern/)

Các ví dụ về Factory Pattern trong Go:

- **Simple Factory**: Tạo objects đơn giản với factory function
- **Factory Method**: Abstract factory với interface
- **Builder Pattern**: Xây dựng complex objects từng bước
- **Duck Typing**: Go's approach to polymorphism
- **Signature Demo**: Function signatures as types

**Files:**
- [factories_simple.go](factoryMethodParttern/factories_simple.go) - Basic factory
- [advanced_factory.go](factoryMethodParttern/advanced_factory.go) - Advanced patterns
- [builder.go](factoryMethodParttern/builder.go) - Builder pattern
- [duck_typing_demo.go](factoryMethodParttern/duck_typing_demo.go) - Duck typing
- [signature_demo.go](factoryMethodParttern/signature_demo.go) - Function signatures

**Chạy:**
```bash
cd factoryMethodParttern
go run main_simple.go factories_simple.go car.go bike.go interfaces.go
go run main_advanced.go advanced_factory.go builder.go interfaces.go
```

### 2. Dependency Injection
**Thư mục:** [`dependencyInjection/`](dependencyInjection/)

Dependency Injection pattern giúp code linh hoạt, dễ test và maintain.

**Concepts:**
- Constructor Injection
- Service Factory Pattern
- Interface-based design
- Loose coupling

**Files:**
- [main.go](dependencyInjection/main.go) - DI setup
- [service/factory.go](dependencyInjection/service/factory.go) - Service factory
- [service/emailService.go](dependencyInjection/service/emailService.go) - Email service interface
- [service/gmailService.go](dependencyInjection/service/gmailService.go) - Gmail implementation
- [service/outlookService.go](dependencyInjection/service/outlookService.go) - Outlook implementation

**Chạy:**
```bash
cd dependencyInjection
go run main.go
```

### 3. Interface
**Thư mục:** [`interface/`](interface/)

Học về Go interfaces và cách sử dụng chúng hiệu quả.

**Chạy:**
```bash
cd interface
go run main.go
```

---

## ⚡ Concurrency Patterns

**Thư mục:** [`concurrency-parttern/`](concurrency-parttern/)

Các patterns quan trọng để xử lý concurrency trong Go.

### 1. Pipeline Pattern
**File:** [pipeline/pipeline.go](concurrency-parttern/pipeline/pipeline.go)

- Chain of processing stages
- Data flows through channels
- Each stage runs concurrently

### 2. Fan-Out/Fan-In Pattern
**File:** [fanoutin/fanoutin.go](concurrency-parttern/fanoutin/fanoutin.go)

- **Fan-Out**: Phân phối work đến multiple workers
- **Fan-In**: Kết hợp results từ multiple sources
- Parallelization for performance

### 3. Worker Pool Pattern
**File:** [workerpool/workerpool.go](concurrency-parttern/workerpool/workerpool.go)

- Fixed number of workers
- Task queue
- Load balancing
- Resource management

### 4. Producer-Consumer Pattern
**File:** [producer/producer.go](concurrency-parttern/producer/producer.go)

- Producers generate data
- Consumers process data
- Buffer with channels
- Decoupling producers/consumers

### 5. Pub/Sub Pattern
**File:** [pubsub/pubsub.go](concurrency-parttern/pubsub/pubsub.go)

- Publisher broadcasts messages
- Multiple subscribers
- Topic-based routing
- Asynchronous communication

**Chạy các patterns:**
```bash
cd concurrency-parttern
go run pipeline/pipeline.go
go run fanoutin/fanoutin.go
go run workerpool/workerpool.go
go run producer/producer.go
go run pubsub/pubsub.go
```

---

## 📨 Message Queue & Messaging

### 1. In-Memory Message Queue
**Thư mục:** [`messageQueue/`](messageQueue/)

Message queue implementation sử dụng Go channels.

**Features:**
- Multiple topics
- Multiple producers/consumers
- Thread-safe operations
- Buffer management

**Files:**
- [main.go](messageQueue/main.go) - In-memory queue với channels
- [redis_demo.go](messageQueue/redis_demo.go) - Redis Pub/Sub

**Chạy:**
```bash
cd messageQueue
go run main.go

# Redis demo (cần Redis server)
brew install redis && brew services start redis
go run redis_demo.go
```

📖 **Chi tiết:** [messageQueue/README.md](messageQueue/README.md)

### 2. RabbitMQ
**Thư mục:** [`rabbitMQ/`](rabbitMQ/)

Production-ready message broker với advanced features.

**Features:**
- Multiple exchange types (Direct, Fanout, Topic, Headers)
- Work queues với load balancing
- Pub/Sub pattern
- Connection pooling
- Channel pooling
- Concurrent producers/consumers
- Thread safety

**Files:**
- [main.go](rabbitMQ/main.go) - Basic RabbitMQ demo
- [producer/main.go](rabbitMQ/producer/main.go) - Message producer
- [consumer/main.go](rabbitMQ/consumer/main.go) - Message consumer
- [work_queue/](rabbitMQ/work_queue/) - Work queue pattern
- [exchange_demo/](rabbitMQ/exchange_demo/) - Exchange types
- [channel_pool_demo.go](rabbitMQ/channel_pool_demo.go) - Channel pooling
- [concurrent_producer_demo.go](rabbitMQ/concurrent_producer_demo.go) - Concurrent patterns
- [demo_thread_safety.go](rabbitMQ/demo_thread_safety.go) - Thread safety
- [go_vs_rabbitmq_comparison.go](rabbitMQ/go_vs_rabbitmq_comparison.go) - Go channels vs RabbitMQ
- [pubsub_comparison.go](rabbitMQ/pubsub_comparison.go) - Pub/Sub comparison

**Setup & Chạy:**
```bash
# Cài đặt RabbitMQ
brew install rabbitmq
brew services start rabbitmq

# Management UI: http://localhost:15672 (guest/guest)

# Chạy demos
cd rabbitMQ
go run producer/main.go   # Terminal 1
go run consumer/main.go   # Terminal 2

# Work queue
go run work_queue/worker.go  # Terminal 1
go run work_queue/task.go    # Terminal 2

# Exchange demos
go run exchange_demo/fanout_publisher.go
go run exchange_demo/fanout_subscriber.go
```

📖 **Chi tiết:** [rabbitMQ/README.md](rabbitMQ/README.md)

### 3. Redis Queue
**Thư mục:** [`reditQueue/`](reditQueue/)

Queue implementation với Redis.

---

## 🗄️ Database & Search

### 1. Elasticsearch
**Thư mục:** [`elasticsearch/`](elasticsearch/)

Full-text search engine với Go.

**Features:**
- Document indexing
- Full-text search
- Complex queries
- Aggregations
- MySQL to Elasticsearch sync
- Advanced search patterns

**Files:**
- [main.go](elasticsearch/main.go) - Basic operations (CRUD, search)
- [advanced_examples.go](elasticsearch/advanced_examples.go) - Advanced queries, aggregations
- [mysql_elasticsearch_example.go](elasticsearch/mysql_elasticsearch_example.go) - MySQL sync

**Setup & Chạy:**
```bash
# Cài đặt Elasticsearch với Docker
docker run -d \
  --name elasticsearch \
  -p 9200:9200 \
  -e "discovery.type=single-node" \
  -e "xpack.security.enabled=false" \
  docker.elastic.co/elasticsearch/elasticsearch:8.11.1

# Chạy demos
cd elasticsearch
go mod tidy
go run main.go
go run advanced_examples.go
```

📖 **Chi tiết:** [elasticsearch/README.md](elasticsearch/README.md)

---

## 🌐 API Development

### 1. GraphQL
**Thư mục:** [`graphQL/`](graphQL/)

GraphQL API với Go - query language cho APIs.

**Features:**
- GraphQL schema definition
- Queries và Mutations
- GraphQL server
- GraphQL client

**Files:**
- [main.go](graphQL/main.go) - GraphQL server
- [client.go](graphQL/client.go) - GraphQL client
- [schema/](graphQL/schema/) - GraphQL schemas

**Chạy:**
```bash
cd graphQL
go mod tidy
go run main.go
```

### 2. gRPC
**Thư mục:** [`gRPC/`](gRPC/)

High-performance RPC framework với Protocol Buffers.

**Features:**
- Protocol Buffers definition
- gRPC server implementation
- gRPC client implementation
- Binary serialization
- HTTP/2 based

**Files:**
- [hello.proto](gRPC/hello.proto) - Protocol buffer definition
- [server/main.go](gRPC/server/main.go) - gRPC server
- [client/main.go](gRPC/client/main.go) - gRPC client
- [hellopb/](gRPC/hellopb/) - Generated protobuf code

**Setup & Chạy:**
```bash
cd gRPC

# Generate protobuf code (nếu cần)
protoc --go_out=. --go-grpc_out=. hello.proto

# Terminal 1: Start server
go run server/main.go

# Terminal 2: Run client
go run client/main.go
```

---

## 🤖 AI & Machine Learning

**Thư mục:** [`AI/`](AI/)

Các demo AI cơ bản với Go.

**Features:**
- Neural Networks (Perceptron)
- Machine Learning basics
- Training và Gradient Descent
- XOR Logic Gate learning
- Classification problems
- Sentiment Analysis
- AI Chatbot với pattern matching

**Files:**
- [main.go](AI/main.go) - Neural network & ML demos
- [chatbot.go](AI/chatbot.go) - Simple AI chatbot

**Chạy:**
```bash
cd AI
go run main.go      # Neural network demos
go run chatbot.go   # AI chatbot
```

📖 **Chi tiết:** [AI/README.md](AI/README.md)

---

## 🏛️ Architecture Patterns

### Event Sourcing
**Thư mục:** [`event-sourcing/`](event-sourcing/)

Event Sourcing pattern - lưu trữ sequence of events thay vì current state.

**Concepts:**
- Events thay vì State
- Event Store (in-memory, persistent)
- Event Replay để rebuild state
- Aggregate pattern
- CQRS (Command Query Responsibility Segregation)
- Event versioning
- Snapshots để optimize
- Projections

**Files:**
- [main.go](event-sourcing/main.go) - Basic event sourcing
- [advanced_example.go](event-sourcing/advanced_example.go) - Advanced features (snapshots, CQRS, event versioning)

**Chạy:**
```bash
cd event-sourcing
go run main.go
go run advanced_example.go
```

📖 **Chi tiết:** [event-sourcing/README.md](event-sourcing/README.md)

---

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- Docker (cho Elasticsearch, RabbitMQ)
- Redis (cho Redis demos)
- Protocol Buffers compiler (cho gRPC)

### Clone Repository
```bash
git clone https://github.com/hungbv94101/go-study.git
cd go-study
```

### Chạy một demo cụ thể
```bash
# Ví dụ: Chạy concurrency patterns
cd concurrency-parttern
go run pipeline/pipeline.go

# Ví dụ: Chạy RabbitMQ demo
cd rabbitMQ
brew install rabbitmq
brew services start rabbitmq
go run producer/main.go
```

---

## 📚 Learning Path Gợi Ý

### 1. **Beginner** - Go Basics
- [x] [interface/](interface/) - Hiểu về interfaces
- [x] [factoryMethodParttern/](factoryMethodParttern/) - Design patterns cơ bản
- [x] [dependencyInjection/](dependencyInjection/) - Dependency injection

### 2. **Intermediate** - Concurrency
- [x] [concurrency-parttern/](concurrency-parttern/) - Tất cả concurrency patterns
  - Pipeline, Fan-Out/Fan-In, Worker Pool, Producer-Consumer, Pub/Sub

### 3. **Intermediate** - Messaging
- [x] [messageQueue/](messageQueue/) - In-memory queue
- [x] [rabbitMQ/](rabbitMQ/) - Production message broker
- [x] [reditQueue/](reditQueue/) - Redis queue

### 4. **Advanced** - APIs & Services
- [x] [graphQL/](graphQL/) - GraphQL API
- [x] [gRPC/](gRPC/) - High-performance RPC

### 5. **Advanced** - Data & Search
- [x] [elasticsearch/](elasticsearch/) - Full-text search
- [x] [event-sourcing/](event-sourcing/) - Event sourcing architecture

### 6. **Specialized** - AI/ML
- [x] [AI/](AI/) - Machine learning & AI chatbot

---

## 🛠️ Tech Stack

- **Language:** Go 1.21+
- **Message Brokers:** RabbitMQ, Redis
- **Search:** Elasticsearch
- **API:** GraphQL, gRPC
- **Databases:** MySQL (trong Elasticsearch demo)
- **Containerization:** Docker

---

## 📖 Resources

### Official Documentation
- [Go Documentation](https://go.dev/doc/)
- [RabbitMQ Tutorials](https://www.rabbitmq.com/tutorials)
- [Elasticsearch Go Client](https://github.com/elastic/go-elasticsearch)
- [gRPC Go Quick Start](https://grpc.io/docs/languages/go/quickstart/)
- [GraphQL Go](https://github.com/graphql-go/graphql)

### Recommended Reading
- **Design Patterns**: "Design Patterns in Go" 
- **Concurrency**: "Concurrency in Go" by Katherine Cox-Buday
- **Event Sourcing**: "Event Sourcing" by Martin Fowler

---

## 📝 Notes

- Mỗi thư mục con có README.md riêng với hướng dẫn chi tiết
- Code được comment kỹ để dễ hiểu
- Các demo có thể chạy độc lập
- Setup instructions cho từng service được cung cấp đầy đủ

---

## 👤 Author

**hungbv94101**

- GitHub: [@hungbv94101](https://github.com/hungbv94101)

---

## 📅 Last Updated

January 13, 2026

---

**Happy Coding! 🚀**
