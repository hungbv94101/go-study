# Event Sourcing Demo với Go

Demo đơn giản về **Event Sourcing pattern** - một architectural pattern trong đó ta lưu trữ một sequence of events thay vì lưu current state của dữ liệu.

## 🎯 **Event Sourcing là gì?**

### **Traditional approach (State-based):**
```
Database: [User: John, Balance: $1000]
```
- Chỉ lưu trạng thái hiện tại
- Mất đi lịch sử thay đổi
- Khó debug và audit

### **Event Sourcing approach:**
```
Event Store: 
1. AccountCreated(John, $500)
2. MoneyDeposited($300)
3. MoneyWithdrawn($100)
4. MoneyDeposited($300)
Current State = Replay all events = $1000
```
- Lưu trữ tất cả events
- State được rebuild từ events
- Có đầy đủ audit trail

## 🏗️ **Kiến trúc Demo**

```
📱 Application
    ├── 📝 Events (AccountCreated, MoneyDeposited, etc.)
    ├── 🏪 Event Store (InMemory / JSON File)
    ├── 🏛️ Aggregates (AccountAggregate)  
    ├── 🎭 Services (AccountService)
    └── 📊 Projections (AccountSummary)
```

## 📁 **Files trong Demo**

### 1. [main.go](main.go) - Basic Event Sourcing Demo
**Tính năng:**
- ✅ **Events**: AccountCreated, MoneyDeposited, MoneyWithdrawn, AccountFrozen
- ✅ **Event Store**: In-memory storage
- ✅ **Event Replay**: Rebuild account state từ events
- ✅ **Business Logic**: Banking operations với validation
- ✅ **Event History**: Xem timeline đầy đủ của account

### 2. [advanced_example.go](advanced_example.go) - Advanced Features  
**Tính năng:**
- ✅ **JSON Persistence**: Lưu events vào file JSON
- ✅ **Event Projections**: Tạo reports từ events
- ✅ **Multiple Accounts**: Demo với nhiều accounts
- ✅ **Summary Reports**: Analytics và metrics

## 🚀 **Cách chạy**

### **Basic Demo:**
```bash
go mod tidy
go run main.go
```

### **Advanced Demo:**
```bash
go run advanced_example.go
```

## 📊 **Event Types trong Demo**

### **1. AccountCreated Event**
```json
{
  "event_type": "AccountCreated",
  "aggregate_id": "account-uuid",
  "timestamp": "2026-01-05T10:00:00Z",
  "event_data": {
    "account_id": "account-uuid",
    "account_name": "John Doe",
    "initial_balance": 1000.0
  }
}
```

### **2. MoneyDeposited Event**
```json
{
  "event_type": "MoneyDeposited", 
  "aggregate_id": "account-uuid",
  "timestamp": "2026-01-05T10:05:00Z",
  "event_data": {
    "amount": 500.0,
    "description": "Salary payment"
  }
}
```

### **3. MoneyWithdrawn Event**
```json
{
  "event_type": "MoneyWithdrawn",
  "aggregate_id": "account-uuid", 
  "timestamp": "2026-01-05T10:10:00Z",
  "event_data": {
    "amount": 200.0,
    "description": "Rent payment"
  }
}
```

## 🔄 **Event Replay Process**

```go
// Rebuild account state từ events
func (as *AccountService) ReplayEvents(events []Event) (*AccountAggregate, error) {
    var account *AccountAggregate
    
    for _, event := range events {
        switch e := event.(type) {
        case AccountCreatedEvent:
            account = &AccountAggregate{
                ID: e.AccountID,
                Name: e.AccountName,
                Balance: e.InitialBalance,
                // ...
            }
        case MoneyDepositedEvent:
            account.Balance += e.Amount
        case MoneyWithdrawnEvent:
            account.Balance -= e.Amount
        // ... other events
        }
    }
    return account, nil
}
```

## 💡 **Lợi ích của Event Sourcing**

### **✅ Advantages:**
- **Complete Audit Trail**: Mọi thay đổi đều được ghi lại
- **Temporal Queries**: Có thể query state tại bất kỳ thời điểm nào
- **Event Replay**: Debug dễ dàng bằng cách replay events  
- **Multiple Projections**: Tạo nhiều views từ cùng events
- **Immutable Events**: Events không bao giờ thay đổi
- **Analytics**: Dễ dàng phân tích business patterns

### **❌ Challenges:**
- **Complexity**: Phức tạp hơn CRUD đơn giản
- **Storage**: Cần lưu nhiều events hơn
- **Event Versioning**: Khó handle khi event schema thay đổi
- **Learning Curve**: Team cần học event-driven thinking

## 🎯 **Khi nào dùng Event Sourcing?**

### **✅ Good for:**
- **Financial Systems**: Banking, payments (cần audit trail)
- **E-commerce**: Order processing, inventory tracking
- **Gaming**: Player actions, game state changes
- **IoT**: Sensor data, device events
- **Compliance**: Regulations require complete audit

### **❌ Not good for:**
- **Simple CRUD apps**: Overkill cho basic applications
- **Read-heavy systems**: Nếu chủ yếu là queries
- **Small projects**: Complexity không đáng
- **Real-time constraints**: Event replay có thể chậm

## 🔍 **Event Store Implementations**

### **Production Options:**
- **EventStore**: Chuyên dụng cho Event Sourcing
- **Apache Kafka**: High-throughput event streaming
- **PostgreSQL**: SQL với JSONB events
- **MongoDB**: Document-based events
- **AWS DynamoDB**: NoSQL với event streams

### **Demo Implementation:**
```go
// In-Memory (Development)
type InMemoryEventStore struct {
    events []Event
}

// JSON File (Simple persistence)  
type JSONEventStore struct {
    filePath string
    events   []map[string]interface{}
}
```

## 📈 **Pattern Extensions**

### **CQRS (Command Query Responsibility Segregation):**
```
Commands → Event Store → Events → Read Models/Projections
```

### **Event Projections:**
```go
// Different views từ same events
type AccountSummaryProjection struct {
    TotalAccounts   int
    TotalBalance    float64
    TotalDeposits   float64
    FrozenAccounts  int
}
```

### **Snapshots** (for performance):
```go
// Lưu state tại một thời điểm để không phải replay tất cả events
type AccountSnapshot struct {
    AggregateID string
    Version     int  
    State       AccountAggregate
    Timestamp   time.Time
}
```

## 🎯 **Next Steps**

Để mở rộng demo này:

1. **Add Snapshots**: Optimize performance cho large event streams
2. **Add CQRS**: Tách read/write models  
3. **Add Event Versioning**: Handle schema evolution
4. **Add Sagas**: Coordinate multi-aggregate transactions
5. **Add Projections**: Build different read models
6. **Add Real Database**: PostgreSQL, MongoDB integration
7. **Add Messaging**: Kafka, RabbitMQ integration

Event Sourcing là một pattern mạnh mẽ nhưng phức tạp. Demo này cho thấy các concepts cơ bản và cách implement trong Go! 🚀