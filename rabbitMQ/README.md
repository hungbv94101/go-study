# RabbitMQ Demo với Go

## Cơ chế hoạt động của RabbitMQ

### 1. Khái niệm cơ bản
- **Producer**: Gửi messages
- **Queue**: Nơi lưu trữ messages 
- **Consumer**: Nhận và xử lý messages
- **Exchange**: Định tuyến messages đến queues
- **Binding**: Kết nối giữa exchange và queue

### 2. Exchange Types
- **Direct**: Routing theo routing key chính xác
- **Topic**: Routing theo pattern matching
- **Fanout**: Broadcast đến tất cả queues
- **Headers**: Routing theo headers

### 3. Chạy RabbitMQ Server
```bash
# Cài đặt RabbitMQ
brew install rabbitmq

# Khởi động RabbitMQ server
rabbitmq-server

# Management UI: http://localhost:15672
# Default credentials: guest/guest
```

### 4. Chạy Demo
```bash
# Terminal 1: Chạy consumer
go run consumer/main.go

# Terminal 2: Chạy producer  
go run producer/main.go

# Terminal 3: Work queue demo
go run work_queue/worker.go
go run work_queue/task.go
```