package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
)

// JSONEventStore lưu events vào file JSON thay vì memory
type JSONEventStore struct {
	filePath string
	events   []map[string]interface{}
}

func NewJSONEventStore(filePath string) *JSONEventStore {
	store := &JSONEventStore{
		filePath: filePath,
		events:   make([]map[string]interface{}, 0),
	}
	store.loadFromFile()
	return store
}

func (jes *JSONEventStore) SaveEvent(event Event) error {
	// Convert event to map for JSON serialization
	eventMap := map[string]interface{}{
		"id":           uuid.New().String(),
		"event_type":   event.GetEventType(),
		"aggregate_id": event.GetAggregateID(),
		"timestamp":    event.GetTimestamp(),
		"event_data":   event.GetEventData(),
	}

	jes.events = append(jes.events, eventMap)

	if err := jes.saveToFile(); err != nil {
		return fmt.Errorf("failed to save event to file: %w", err)
	}

	fmt.Printf("✅ Event persisted to JSON: %s for account %s\n",
		event.GetEventType(), event.GetAggregateID())
	return nil
}

func (jes *JSONEventStore) GetEvents(aggregateID string) ([]Event, error) {
	var accountEvents []Event

	for _, eventMap := range jes.events {
		if eventMap["aggregate_id"].(string) == aggregateID {
			event, err := jes.mapToEvent(eventMap)
			if err != nil {
				return nil, fmt.Errorf("failed to convert map to event: %w", err)
			}
			accountEvents = append(accountEvents, event)
		}
	}

	return accountEvents, nil
}

func (jes *JSONEventStore) GetAllEvents() ([]Event, error) {
	var allEvents []Event

	for _, eventMap := range jes.events {
		event, err := jes.mapToEvent(eventMap)
		if err != nil {
			return nil, fmt.Errorf("failed to convert map to event: %w", err)
		}
		allEvents = append(allEvents, event)
	}

	return allEvents, nil
}

func (jes *JSONEventStore) mapToEvent(eventMap map[string]interface{}) (Event, error) {
	eventType := eventMap["event_type"].(string)
	aggregateID := eventMap["aggregate_id"].(string)
	timestamp, _ := time.Parse(time.RFC3339Nano, eventMap["timestamp"].(string))

	baseEvent := BaseEvent{
		EventType:   eventType,
		AggregateID: aggregateID,
		Timestamp:   timestamp,
	}

	switch eventType {
	case "AccountCreated":
		eventData := eventMap["event_data"].(map[string]interface{})
		return AccountCreatedEvent{
			BaseEvent:      baseEvent,
			AccountID:      eventData["account_id"].(string),
			AccountName:    eventData["account_name"].(string),
			InitialBalance: eventData["initial_balance"].(float64),
		}, nil

	case "MoneyDeposited":
		eventData := eventMap["event_data"].(map[string]interface{})
		return MoneyDepositedEvent{
			BaseEvent:   baseEvent,
			Amount:      eventData["amount"].(float64),
			Description: eventData["description"].(string),
		}, nil

	case "MoneyWithdrawn":
		eventData := eventMap["event_data"].(map[string]interface{})
		return MoneyWithdrawnEvent{
			BaseEvent:   baseEvent,
			Amount:      eventData["amount"].(float64),
			Description: eventData["description"].(string),
		}, nil

	case "AccountFrozen":
		eventData := eventMap["event_data"].(map[string]interface{})
		return AccountFrozenEvent{
			BaseEvent: baseEvent,
			Reason:    eventData["reason"].(string),
		}, nil

	case "AccountUnfrozen":
		eventData := eventMap["event_data"].(map[string]interface{})
		return AccountUnfrozenEvent{
			BaseEvent: baseEvent,
			Reason:    eventData["reason"].(string),
		}, nil

	default:
		return nil, fmt.Errorf("unknown event type: %s", eventType)
	}
}

func (jes *JSONEventStore) saveToFile() error {
	data, err := json.MarshalIndent(jes.events, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(jes.filePath, data, 0644)
}

func (jes *JSONEventStore) loadFromFile() error {
	if _, err := os.Stat(jes.filePath); os.IsNotExist(err) {
		// File doesn't exist, start with empty events
		return nil
	}

	data, err := ioutil.ReadFile(jes.filePath)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return json.Unmarshal(data, &jes.events)
}

// EventProjection - Ví dụ về Event Projection cho reporting
type AccountSummaryProjection struct {
	TotalAccounts    int                `json:"total_accounts"`
	TotalBalance     float64            `json:"total_balance"`
	TotalDeposits    float64            `json:"total_deposits"`
	TotalWithdrawals float64            `json:"total_withdrawals"`
	FrozenAccounts   int                `json:"frozen_accounts"`
	AccountBalances  map[string]float64 `json:"account_balances"`
	LastUpdated      time.Time          `json:"last_updated"`
}

// ProjectionService tạo các projection từ events
type ProjectionService struct {
	eventStore EventStore
}

func NewProjectionService(eventStore EventStore) *ProjectionService {
	return &ProjectionService{
		eventStore: eventStore,
	}
}

func (ps *ProjectionService) BuildAccountSummary() (*AccountSummaryProjection, error) {
	events, err := ps.eventStore.GetAllEvents()
	if err != nil {
		return nil, err
	}

	projection := &AccountSummaryProjection{
		AccountBalances: make(map[string]float64),
		LastUpdated:     time.Now(),
	}

	accountStates := make(map[string]*AccountAggregate)

	// Process tất cả events để build projection
	for _, event := range events {
		aggregateID := event.GetAggregateID()

		switch e := event.(type) {
		case AccountCreatedEvent:
			projection.TotalAccounts++
			accountStates[aggregateID] = &AccountAggregate{
				ID:       e.AccountID,
				Name:     e.AccountName,
				Balance:  e.InitialBalance,
				IsFrozen: false,
			}
			projection.AccountBalances[aggregateID] = e.InitialBalance
			projection.TotalBalance += e.InitialBalance

		case MoneyDepositedEvent:
			projection.TotalDeposits += e.Amount
			if account, exists := accountStates[aggregateID]; exists {
				account.Balance += e.Amount
				projection.AccountBalances[aggregateID] = account.Balance
			}
			projection.TotalBalance += e.Amount

		case MoneyWithdrawnEvent:
			projection.TotalWithdrawals += e.Amount
			if account, exists := accountStates[aggregateID]; exists {
				account.Balance -= e.Amount
				projection.AccountBalances[aggregateID] = account.Balance
			}
			projection.TotalBalance -= e.Amount

		case AccountFrozenEvent:
			if account, exists := accountStates[aggregateID]; exists {
				if !account.IsFrozen {
					account.IsFrozen = true
					projection.FrozenAccounts++
				}
			}

		case AccountUnfrozenEvent:
			if account, exists := accountStates[aggregateID]; exists {
				if account.IsFrozen {
					account.IsFrozen = false
					projection.FrozenAccounts--
				}
			}
		}
	}

	return projection, nil
}

func main() {
	fmt.Println("=== Advanced Event Sourcing Demo ===")
	fmt.Println("Features: JSON Persistence + Event Projections\n")

	// Sử dụng JSON Event Store thay vì In-Memory
	eventStore := NewJSONEventStore("events.json")
	accountService := NewAccountService(eventStore)
	projectionService := NewProjectionService(eventStore)

	// Demo
	if err := runAdvancedDemo(accountService, projectionService); err != nil {
		log.Fatalf("Demo failed: %v", err)
	}

	// Cleanup
	os.Remove("events.json")
	fmt.Println("\n=== Advanced Demo Complete ===")
}

func runAdvancedDemo(accountService *AccountService, projectionService *ProjectionService) error {
	fmt.Println("--- Creating Multiple Accounts ---")

	// Tạo nhiều accounts
	accounts := []struct {
		name    string
		balance float64
	}{
		{"Alice Johnson", 5000.0},
		{"Bob Smith", 3000.0},
		{"Carol Davis", 7500.0},
	}

	var accountIDs []string
	for _, acc := range accounts {
		id, err := accountService.CreateAccount(acc.name, acc.balance)
		if err != nil {
			return err
		}
		accountIDs = append(accountIDs, id)
		fmt.Printf("🏦 Created account for %s: %s\n", acc.name, id)
	}

	fmt.Println("\n--- Simulating Transactions ---")

	// Alice gửi tiền
	accountService.DepositMoney(accountIDs[0], 1000.0, "Monthly salary")
	accountService.DepositMoney(accountIDs[0], 500.0, "Freelance payment")

	// Bob rút tiền
	accountService.WithdrawMoney(accountIDs[1], 500.0, "Rent payment")
	accountService.WithdrawMoney(accountIDs[1], 200.0, "Utilities")

	// Carol gửi và rút
	accountService.DepositMoney(accountIDs[2], 2000.0, "Investment return")
	accountService.WithdrawMoney(accountIDs[2], 1500.0, "Vacation expense")

	// Freeze Bob's account
	accountService.FreezeAccount(accountIDs[1], "Suspected fraud")

	fmt.Println("\n--- Building Account Summary Projection ---")

	summary, err := projectionService.BuildAccountSummary()
	if err != nil {
		return err
	}

	// Display summary
	fmt.Printf("📊 ACCOUNT SUMMARY REPORT\n")
	fmt.Printf("========================\n")
	fmt.Printf("Total Accounts: %d\n", summary.TotalAccounts)
	fmt.Printf("Total Balance: $%.2f\n", summary.TotalBalance)
	fmt.Printf("Total Deposits: $%.2f\n", summary.TotalDeposits)
	fmt.Printf("Total Withdrawals: $%.2f\n", summary.TotalWithdrawals)
	fmt.Printf("Frozen Accounts: %d\n", summary.FrozenAccounts)
	fmt.Printf("Last Updated: %s\n\n", summary.LastUpdated.Format("2006-01-02 15:04:05"))

	fmt.Println("Account Balances:")
	for accountID, balance := range summary.AccountBalances {
		account, _ := accountService.GetAccountByID(accountID)
		status := "Active"
		if account.IsFrozen {
			status = "🧊 Frozen"
		}
		fmt.Printf("  • %s (%s): $%.2f [%s]\n", account.Name, accountID[:8]+"...", balance, status)
	}

	fmt.Println("\n--- Event Store Persistence Demo ---")
	fmt.Printf("📁 Events have been saved to 'events.json'\n")

	// Read and display JSON file content
	data, err := ioutil.ReadFile("events.json")
	if err != nil {
		return err
	}

	var events []map[string]interface{}
	json.Unmarshal(data, &events)
	fmt.Printf("📝 Total events in JSON file: %d\n", len(events))

	// Display first few events
	fmt.Println("\nFirst 3 events in JSON:")
	for i := 0; i < 3 && i < len(events); i++ {
		eventType := events[i]["event_type"]
		timestamp := events[i]["timestamp"]
		fmt.Printf("  %d. %s at %s\n", i+1, eventType, timestamp)
	}

	return nil
}
