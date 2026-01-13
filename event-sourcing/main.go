package main

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// Event interface định nghĩa cấu trúc cơ bản của một event
type Event interface {
	GetEventType() string
	GetAggregateID() string
	GetTimestamp() time.Time
	GetEventData() interface{}
}

// BaseEvent chứa các thông tin chung của mọi event
type BaseEvent struct {
	EventType   string      `json:"event_type"`
	AggregateID string      `json:"aggregate_id"`
	Timestamp   time.Time   `json:"timestamp"`
	EventData   interface{} `json:"event_data"`
}

func (e BaseEvent) GetEventType() string {
	return e.EventType
}

func (e BaseEvent) GetAggregateID() string {
	return e.AggregateID
}

func (e BaseEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

func (e BaseEvent) GetEventData() interface{} {
	return e.EventData
}

// Account Events - Định nghĩa các sự kiện liên quan đến tài khoản ngân hàng

// AccountCreatedEvent - Sự kiện tạo tài khoản
type AccountCreatedEvent struct {
	BaseEvent
	AccountID      string  `json:"account_id"`
	AccountName    string  `json:"account_name"`
	InitialBalance float64 `json:"initial_balance"`
}

// MoneyDepositedEvent - Sự kiện gửi tiền
type MoneyDepositedEvent struct {
	BaseEvent
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

// MoneyWithdrawnEvent - Sự kiện rút tiền
type MoneyWithdrawnEvent struct {
	BaseEvent
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

// AccountFrozenEvent - Sự kiện đóng băng tài khoản
type AccountFrozenEvent struct {
	BaseEvent
	Reason string `json:"reason"`
}

// AccountUnfrozenEvent - Sự kiện mở băng tài khoản
type AccountUnfrozenEvent struct {
	BaseEvent
	Reason string `json:"reason"`
}

// AccountAggregate đại diện cho trạng thái hiện tại của một tài khoản
type AccountAggregate struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Balance   float64   `json:"balance"`
	IsFrozen  bool      `json:"is_frozen"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

// EventStore interface để lưu trữ và truy xuất events
type EventStore interface {
	SaveEvent(event Event) error
	GetEvents(aggregateID string) ([]Event, error)
	GetAllEvents() ([]Event, error)
}

// InMemoryEventStore implementation đơn giản lưu trữ events trong memory
type InMemoryEventStore struct {
	events []Event
}

func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make([]Event, 0),
	}
}

func (es *InMemoryEventStore) SaveEvent(event Event) error {
	es.events = append(es.events, event)
	fmt.Printf("✅ Event saved: %s for account %s\n",
		event.GetEventType(), event.GetAggregateID())
	return nil
}

func (es *InMemoryEventStore) GetEvents(aggregateID string) ([]Event, error) {
	var accountEvents []Event
	for _, event := range es.events {
		if event.GetAggregateID() == aggregateID {
			accountEvents = append(accountEvents, event)
		}
	}
	return accountEvents, nil
}

func (es *InMemoryEventStore) GetAllEvents() ([]Event, error) {
	return es.events, nil
}

// AccountService xử lý business logic và tương tác với Event Store
type AccountService struct {
	eventStore EventStore
}

func NewAccountService(eventStore EventStore) *AccountService {
	return &AccountService{
		eventStore: eventStore,
	}
}

// CreateAccount tạo tài khoản mới
func (as *AccountService) CreateAccount(name string, initialBalance float64) (string, error) {
	accountID := uuid.New().String()

	event := AccountCreatedEvent{
		BaseEvent: BaseEvent{
			EventType:   "AccountCreated",
			AggregateID: accountID,
			Timestamp:   time.Now(),
		},
		AccountID:      accountID,
		AccountName:    name,
		InitialBalance: initialBalance,
	}

	if err := as.eventStore.SaveEvent(event); err != nil {
		return "", fmt.Errorf("failed to save account created event: %w", err)
	}

	return accountID, nil
}

// DepositMoney gửi tiền vào tài khoản
func (as *AccountService) DepositMoney(accountID string, amount float64, description string) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	// Kiểm tra tài khoản có tồn tại không
	account, err := as.GetAccountByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	if account.IsFrozen {
		return fmt.Errorf("cannot deposit to frozen account")
	}

	event := MoneyDepositedEvent{
		BaseEvent: BaseEvent{
			EventType:   "MoneyDeposited",
			AggregateID: accountID,
			Timestamp:   time.Now(),
		},
		Amount:      amount,
		Description: description,
	}

	return as.eventStore.SaveEvent(event)
}

// WithdrawMoney rút tiền từ tài khoản
func (as *AccountService) WithdrawMoney(accountID string, amount float64, description string) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	// Kiểm tra tài khoản và số dư
	account, err := as.GetAccountByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	if account.IsFrozen {
		return fmt.Errorf("cannot withdraw from frozen account")
	}

	if account.Balance < amount {
		return fmt.Errorf("insufficient balance: have %.2f, need %.2f",
			account.Balance, amount)
	}

	event := MoneyWithdrawnEvent{
		BaseEvent: BaseEvent{
			EventType:   "MoneyWithdrawn",
			AggregateID: accountID,
			Timestamp:   time.Now(),
		},
		Amount:      amount,
		Description: description,
	}

	return as.eventStore.SaveEvent(event)
}

// FreezeAccount đóng băng tài khoản
func (as *AccountService) FreezeAccount(accountID string, reason string) error {
	account, err := as.GetAccountByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	if account.IsFrozen {
		return fmt.Errorf("account is already frozen")
	}

	event := AccountFrozenEvent{
		BaseEvent: BaseEvent{
			EventType:   "AccountFrozen",
			AggregateID: accountID,
			Timestamp:   time.Now(),
		},
		Reason: reason,
	}

	return as.eventStore.SaveEvent(event)
}

// UnfreezeAccount mở băng tài khoản
func (as *AccountService) UnfreezeAccount(accountID string, reason string) error {
	account, err := as.GetAccountByID(accountID)
	if err != nil {
		return fmt.Errorf("account not found: %w", err)
	}

	if !account.IsFrozen {
		return fmt.Errorf("account is not frozen")
	}

	event := AccountUnfrozenEvent{
		BaseEvent: BaseEvent{
			EventType:   "AccountUnfrozen",
			AggregateID: accountID,
			Timestamp:   time.Now(),
		},
		Reason: reason,
	}

	return as.eventStore.SaveEvent(event)
}

// GetAccountByID tái tạo trạng thái tài khoản từ events (Event Replay)
func (as *AccountService) GetAccountByID(accountID string) (*AccountAggregate, error) {
	events, err := as.eventStore.GetEvents(accountID)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("account not found")
	}

	return as.ReplayEvents(events)
}

// ReplayEvents tái tạo trạng thái từ danh sách events
func (as *AccountService) ReplayEvents(events []Event) (*AccountAggregate, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("no events to replay")
	}

	var account *AccountAggregate

	for _, event := range events {
		switch e := event.(type) {
		case AccountCreatedEvent:
			account = &AccountAggregate{
				ID:        e.AccountID,
				Name:      e.AccountName,
				Balance:   e.InitialBalance,
				IsFrozen:  false,
				CreatedAt: e.Timestamp,
				UpdatedAt: e.Timestamp,
				Version:   1,
			}

		case MoneyDepositedEvent:
			if account == nil {
				return nil, fmt.Errorf("cannot apply MoneyDeposited event without AccountCreated event")
			}
			account.Balance += e.Amount
			account.UpdatedAt = e.Timestamp
			account.Version++

		case MoneyWithdrawnEvent:
			if account == nil {
				return nil, fmt.Errorf("cannot apply MoneyWithdrawn event without AccountCreated event")
			}
			account.Balance -= e.Amount
			account.UpdatedAt = e.Timestamp
			account.Version++

		case AccountFrozenEvent:
			if account == nil {
				return nil, fmt.Errorf("cannot apply AccountFrozen event without AccountCreated event")
			}
			account.IsFrozen = true
			account.UpdatedAt = e.Timestamp
			account.Version++

		case AccountUnfrozenEvent:
			if account == nil {
				return nil, fmt.Errorf("cannot apply AccountUnfrozen event without AccountCreated event")
			}
			account.IsFrozen = false
			account.UpdatedAt = e.Timestamp
			account.Version++

		default:
			return nil, fmt.Errorf("unknown event type: %s", event.GetEventType())
		}
	}

	return account, nil
}

// PrintAccountHistory in lịch sử của tài khoản
func (as *AccountService) PrintAccountHistory(accountID string) error {
	events, err := as.eventStore.GetEvents(accountID)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		fmt.Println("No events found for account:", accountID)
		return nil
	}

	fmt.Printf("\n📜 Account History for %s:\n", accountID)
	fmt.Println("=====================================")

	for i, event := range events {
		fmt.Printf("%d. [%s] %s\n",
			i+1,
			event.GetTimestamp().Format("2006-01-02 15:04:05"),
			event.GetEventType())

		// In chi tiết event data
		switch e := event.(type) {
		case AccountCreatedEvent:
			fmt.Printf("   → Account '%s' created with initial balance: $%.2f\n",
				e.AccountName, e.InitialBalance)
		case MoneyDepositedEvent:
			fmt.Printf("   → Deposited: $%.2f (%s)\n", e.Amount, e.Description)
		case MoneyWithdrawnEvent:
			fmt.Printf("   → Withdrawn: $%.2f (%s)\n", e.Amount, e.Description)
		case AccountFrozenEvent:
			fmt.Printf("   → Account frozen: %s\n", e.Reason)
		case AccountUnfrozenEvent:
			fmt.Printf("   → Account unfrozen: %s\n", e.Reason)
		}

		// Hiển thị current state sau mỗi event
		currentState, _ := as.ReplayEvents(events[:i+1])
		if currentState != nil {
			status := "Active"
			if currentState.IsFrozen {
				status = "Frozen"
			}
			fmt.Printf("   💰 Balance: $%.2f | Status: %s | Version: %d\n\n",
				currentState.Balance, status, currentState.Version)
		}
	}

	return nil
}

func main() {
	fmt.Println("=== Event Sourcing Demo - Banking System ===")
	fmt.Println("Event Sourcing: Thay vì lưu state, ta lưu sequence of events")
	fmt.Println("State được rebuild bằng cách replay các events\n")

	// Khởi tạo Event Store và Account Service
	eventStore := NewInMemoryEventStore()
	accountService := NewAccountService(eventStore)

	// Demo workflow
	if err := runDemo(accountService); err != nil {
		log.Fatalf("Demo failed: %v", err)
	}

	fmt.Println("\n=== Event Sourcing Demo Complete ===")
}

func runDemo(service *AccountService) error {
	fmt.Println("--- 1. Tạo tài khoản ---")
	accountID, err := service.CreateAccount("Nguyễn Văn A", 1000.0)
	if err != nil {
		return err
	}
	fmt.Printf("🏦 Created account: %s\n", accountID)

	// Hiển thị trạng thái hiện tại
	account, _ := service.GetAccountByID(accountID)
	fmt.Printf("💰 Current balance: $%.2f\n\n", account.Balance)

	fmt.Println("--- 2. Gửi tiền ---")
	if err := service.DepositMoney(accountID, 500.0, "Salary payment"); err != nil {
		return err
	}
	if err := service.DepositMoney(accountID, 200.0, "Bonus"); err != nil {
		return err
	}

	account, _ = service.GetAccountByID(accountID)
	fmt.Printf("💰 Balance after deposits: $%.2f\n\n", account.Balance)

	fmt.Println("--- 3. Rút tiền ---")
	if err := service.WithdrawMoney(accountID, 300.0, "Rent payment"); err != nil {
		return err
	}
	if err := service.WithdrawMoney(accountID, 150.0, "Groceries"); err != nil {
		return err
	}

	account, _ = service.GetAccountByID(accountID)
	fmt.Printf("💰 Balance after withdrawals: $%.2f\n\n", account.Balance)

	fmt.Println("--- 4. Đóng băng tài khoản ---")
	if err := service.FreezeAccount(accountID, "Suspicious activity detected"); err != nil {
		return err
	}

	account, _ = service.GetAccountByID(accountID)
	fmt.Printf("🧊 Account frozen: %t\n\n", account.IsFrozen)

	fmt.Println("--- 5. Thử rút tiền khi đã đóng băng ---")
	if err := service.WithdrawMoney(accountID, 100.0, "Emergency"); err != nil {
		fmt.Printf("❌ Error: %v\n\n", err)
	}

	fmt.Println("--- 6. Mở băng tài khoản ---")
	if err := service.UnfreezeAccount(accountID, "Investigation completed"); err != nil {
		return err
	}

	account, _ = service.GetAccountByID(accountID)
	fmt.Printf("✅ Account unfrozen: %t\n", !account.IsFrozen)
	fmt.Printf("💰 Final balance: $%.2f\n", account.Balance)

	fmt.Println("--- 7. Rút tiền sau khi mở băng ---")
	if err := service.WithdrawMoney(accountID, 100.0, "Emergency withdrawal"); err != nil {
		return err
	}

	account, _ = service.GetAccountByID(accountID)
	fmt.Printf("💰 Final balance: $%.2f\n", account.Balance)

	// Hiển thị lịch sử đầy đủ
	if err := service.PrintAccountHistory(accountID); err != nil {
		return err
	}

	// Demo Event Replay
	fmt.Println("--- 8. Demo Event Replay ---")
	fmt.Println("🔄 Rebuilding account state from events...")

	events, _ := service.(*AccountService).eventStore.GetEvents(accountID)
	fmt.Printf("📝 Total events stored: %d\n", len(events))

	// Replay từng bước
	for i := 1; i <= len(events); i++ {
		partialState, _ := service.ReplayEvents(events[:i])
		fmt.Printf("After event %d: Balance=%.2f, Frozen=%t, Version=%d\n",
			i, partialState.Balance, partialState.IsFrozen, partialState.Version)
	}

	return nil
}
