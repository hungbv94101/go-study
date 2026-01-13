package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// 🤖 Simple AI Chatbot
type ChatBot struct {
	name      string
	responses map[string][]string
}

// 🧠 Initialize chatbot with predefined responses
func NewChatBot(name string) *ChatBot {
	bot := &ChatBot{
		name:      name,
		responses: make(map[string][]string),
	}

	// Train the bot with responses
	bot.trainResponses()
	return bot
}

// 📚 Train the chatbot with pattern-response pairs
func (bot *ChatBot) trainResponses() {
	// Greetings
	bot.responses["hello"] = []string{
		"Hello! How can I help you today?",
		"Hi there! What's on your mind?",
		"Greetings! How are you doing?",
	}

	bot.responses["hi"] = []string{
		"Hi! Nice to meet you!",
		"Hello! How's your day going?",
		"Hey! What can I do for you?",
	}

	// Questions about AI
	bot.responses["what is ai"] = []string{
		"AI (Artificial Intelligence) is technology that enables machines to simulate human intelligence!",
		"AI helps computers learn, reason, and make decisions like humans do.",
		"Artificial Intelligence is about creating smart machines that can think and learn.",
	}

	bot.responses["how does ai work"] = []string{
		"AI works by training algorithms on data to recognize patterns and make predictions.",
		"AI uses neural networks and machine learning to process information and learn from it.",
		"AI systems learn from examples and use that knowledge to solve new problems.",
	}

	// Personal questions
	bot.responses["how are you"] = []string{
		"I'm doing great! Thanks for asking. How about you?",
		"I'm functioning perfectly! How can I assist you today?",
		"All systems running smoothly! What brings you here?",
	}

	bot.responses["what is your name"] = []string{
		fmt.Sprintf("My name is %s, your friendly AI assistant!", bot.name),
		fmt.Sprintf("I'm %s! Nice to meet you.", bot.name),
		fmt.Sprintf("You can call me %s. I'm here to help!", bot.name),
	}

	// Emotions
	bot.responses["i am sad"] = []string{
		"I'm sorry to hear that. Would you like to talk about it?",
		"That sounds tough. Sometimes talking helps. What's bothering you?",
		"I understand. Life has its ups and downs. Is there anything I can do to help?",
	}

	bot.responses["i am happy"] = []string{
		"That's wonderful! I'm happy to hear that!",
		"Great! What's making you feel so good today?",
		"Awesome! Your positive energy is contagious!",
	}

	// Default responses
	bot.responses["default"] = []string{
		"That's interesting! Can you tell me more?",
		"I'm not sure I understand. Could you rephrase that?",
		"Hmm, that's a new one for me. Can you explain further?",
		"I'm still learning! Could you help me understand better?",
	}

	// Goodbye
	bot.responses["bye"] = []string{
		"Goodbye! It was nice chatting with you!",
		"See you later! Have a great day!",
		"Take care! Feel free to come back anytime!",
	}

	bot.responses["goodbye"] = []string{
		"Goodbye! Thanks for the conversation!",
		"Farewell! Hope to chat again soon!",
		"See you! Have an amazing day ahead!",
	}
}

// 🎯 Find the best response based on input
func (bot *ChatBot) getResponse(input string) string {
	input = strings.ToLower(strings.TrimSpace(input))

	// Check for exact matches or contains
	for pattern, responses := range bot.responses {
		if pattern == "default" {
			continue
		}

		if strings.Contains(input, pattern) || input == pattern {
			// Return random response from available options
			return responses[rand.Intn(len(responses))]
		}
	}

	// Return default response if no match found
	defaultResponses := bot.responses["default"]
	return defaultResponses[rand.Intn(len(defaultResponses))]
}

// 💬 Chat with the bot
func (bot *ChatBot) startChat() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("🤖 %s: Hello! I'm %s, your AI chatbot assistant!\n", bot.name, bot.name)
	fmt.Println("💬 Type 'bye' or 'quit' to end the conversation.")
	fmt.Println("🎯 Try asking me about AI, say hello, or tell me how you're feeling!")
	fmt.Println(strings.Repeat("-", 50))

	for {
		fmt.Print("You: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		input = strings.TrimSpace(input)

		// Check for exit conditions
		if strings.ToLower(input) == "bye" ||
			strings.ToLower(input) == "quit" ||
			strings.ToLower(input) == "goodbye" {
			response := bot.getResponse(input)
			fmt.Printf("🤖 %s: %s\n", bot.name, response)
			break
		}

		// Get and display response
		response := bot.getResponse(input)
		fmt.Printf("🤖 %s: %s\n", bot.name, response)
		fmt.Println()
	}
}

// 🧪 Demo conversation
func demoConversation() {
	fmt.Println("=== 🤖 AI Chatbot Demo ===")

	bot := NewChatBot("AIBot")

	// Simulate some conversations
	testInputs := []string{
		"Hello",
		"What is AI?",
		"How does AI work?",
		"What is your name?",
		"I am happy today",
		"I feel sad",
		"Tell me about machine learning",
		"Goodbye",
	}

	fmt.Println("🎬 Simulated conversation:")
	fmt.Println(strings.Repeat("-", 40))

	for _, input := range testInputs {
		response := bot.getResponse(input)
		fmt.Printf("Human: %s\n", input)
		fmt.Printf("🤖 %s: %s\n\n", bot.name, response)
		time.Sleep(500 * time.Millisecond) // Small delay for demo effect
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("🚀 Simple AI Chatbot Demo")
	fmt.Println("========================")

	// Run demo first
	demoConversation()

	fmt.Println("🎯 Now try interactive chat!")
	fmt.Print("Press Enter to start chatting...")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// Start interactive chat
	bot := NewChatBot("GoBot")
	bot.startChat()

	fmt.Println("\n🎉 Thanks for chatting! AI Demo completed!")
}
