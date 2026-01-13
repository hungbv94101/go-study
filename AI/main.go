package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// 🧠 Simple Neural Network (Perceptron)
type Perceptron struct {
	weights      []float64
	bias         float64
	learningRate float64
}

// 📊 Training data point
type DataPoint struct {
	inputs []float64
	target float64
}

// 🔧 Initialize perceptron
func NewPerceptron(inputSize int, learningRate float64) *Perceptron {
	weights := make([]float64, inputSize)

	// Random weights initialization
	for i := range weights {
		weights[i] = rand.Float64()*2 - 1 // [-1, 1]
	}

	return &Perceptron{
		weights:      weights,
		bias:         rand.Float64()*2 - 1,
		learningRate: learningRate,
	}
}

// 🧮 Activation function (Sigmoid)
func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

// 📈 Predict function
func (p *Perceptron) Predict(inputs []float64) float64 {
	sum := p.bias

	for i, input := range inputs {
		sum += input * p.weights[i]
	}

	return sigmoid(sum)
}

// 🎯 Train the perceptron
func (p *Perceptron) Train(data []DataPoint, epochs int) {
	fmt.Println("🚀 Starting AI Training...")

	for epoch := 0; epoch < epochs; epoch++ {
		totalError := 0.0

		for _, point := range data {
			// Forward pass
			prediction := p.Predict(point.inputs)

			// Calculate error
			error := point.target - prediction
			totalError += math.Abs(error)

			// Update weights (Gradient Descent)
			for i := range p.weights {
				p.weights[i] += p.learningRate * error * point.inputs[i]
			}
			p.bias += p.learningRate * error
		}

		// Print progress every 100 epochs
		if epoch%100 == 0 {
			avgError := totalError / float64(len(data))
			fmt.Printf("Epoch %d: Average Error = %.4f\n", epoch, avgError)
		}
	}

	fmt.Println("✅ Training completed!")
}

// 🎯 Demo: XOR Problem (Classic AI Example)
func demoXOR() {
	fmt.Println("=== 🤖 AI Demo: XOR Logic Gate ===")
	fmt.Println("Training AI to learn XOR function...")

	// XOR training data
	trainingData := []DataPoint{
		{[]float64{0, 0}, 0}, // 0 XOR 0 = 0
		{[]float64{0, 1}, 1}, // 0 XOR 1 = 1
		{[]float64{1, 0}, 1}, // 1 XOR 0 = 1
		{[]float64{1, 1}, 0}, // 1 XOR 1 = 0
	}

	// Create and train perceptron
	ai := NewPerceptron(2, 0.5)
	ai.Train(trainingData, 1000)

	// Test the trained AI
	fmt.Println("\n🧪 Testing trained AI:")
	testCases := [][]float64{
		{0, 0},
		{0, 1},
		{1, 0},
		{1, 1},
	}

	for _, test := range testCases {
		prediction := ai.Predict(test)
		expected := int(test[0]) ^ int(test[1]) // XOR operation

		fmt.Printf("Input: [%.0f, %.0f] → AI Prediction: %.4f → Expected: %d\n",
			test[0], test[1], prediction, expected)
	}
}

// 🎯 Demo: Simple Classification
func demoClassification() {
	fmt.Println("\n=== 🎯 AI Demo: Simple Classification ===")
	fmt.Println("Training AI to classify points (above/below line)...")

	// Generate training data: classify if point is above line y = x
	var trainingData []DataPoint
	for i := 0; i < 100; i++ {
		x := rand.Float64()*10 - 5 // [-5, 5]
		y := rand.Float64()*10 - 5 // [-5, 5]

		var target float64
		if y > x {
			target = 1 // Above line
		} else {
			target = 0 // Below line
		}

		trainingData = append(trainingData, DataPoint{
			inputs: []float64{x, y},
			target: target,
		})
	}

	// Create and train AI
	ai := NewPerceptron(2, 0.1)
	ai.Train(trainingData, 500)

	// Test with new data
	fmt.Println("\n🧪 Testing classification:")
	testCases := [][]float64{
		{2, 3},  // Above line y=x
		{3, 2},  // Below line y=x
		{-1, 2}, // Above line y=x
		{1, -2}, // Below line y=x
	}

	for _, test := range testCases {
		prediction := ai.Predict(test)
		actual := "Below line"
		if test[1] > test[0] {
			actual = "Above line"
		}

		aiResult := "Below line"
		if prediction > 0.5 {
			aiResult = "Above line"
		}

		fmt.Printf("Point (%.1f, %.1f): AI says '%s' (%.4f) | Actual: '%s'\n",
			test[0], test[1], aiResult, prediction, actual)
	}
}

// 🎯 Demo: Sentiment Analysis (Simple)
func demoSentiment() {
	fmt.Println("\n=== 😊 AI Demo: Simple Sentiment Analysis ===")

	// Simple word scoring system
	positiveWords := map[string]float64{
		"good": 1, "great": 2, "awesome": 3, "excellent": 3,
		"happy": 2, "love": 3, "wonderful": 2, "amazing": 3,
	}

	negativeWords := map[string]float64{
		"bad": -1, "terrible": -3, "awful": -3, "hate": -3,
		"sad": -2, "horrible": -3, "disgusting": -3, "worst": -3,
	}

	// Function to analyze sentiment
	analyzeSentiment := func(text string) (float64, string) {
		words := []string{}
		// Simple word extraction (split by space)
		current := ""
		for _, char := range text {
			if char == ' ' {
				if current != "" {
					words = append(words, current)
					current = ""
				}
			} else {
				current += string(char)
			}
		}
		if current != "" {
			words = append(words, current)
		}

		score := 0.0
		for _, word := range words {
			if val, exists := positiveWords[word]; exists {
				score += val
			}
			if val, exists := negativeWords[word]; exists {
				score += val
			}
		}

		sentiment := "Neutral"
		if score > 0 {
			sentiment = "Positive 😊"
		} else if score < 0 {
			sentiment = "Negative 😢"
		}

		return score, sentiment
	}

	// Test sentences
	testSentences := []string{
		"This is a great day",
		"I love this amazing product",
		"This is terrible and awful",
		"I hate this horrible experience",
		"The weather is okay today",
	}

	fmt.Println("Analyzing sentiment of sentences:")
	for _, sentence := range testSentences {
		score, sentiment := analyzeSentiment(sentence)
		fmt.Printf("'%s' → Score: %.1f, Sentiment: %s\n", sentence, score, sentiment)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("🤖 Welcome to Simple AI Demos!")
	fmt.Println("==============================")

	// Run demos
	demoXOR()
	demoClassification()
	demoSentiment()

	fmt.Println("\n🎉 All AI demos completed!")
	fmt.Println("\n💡 Key AI Concepts Demonstrated:")
	fmt.Println("   • Neural Networks (Perceptron)")
	fmt.Println("   • Machine Learning Training")
	fmt.Println("   • Classification Problems")
	fmt.Println("   • Gradient Descent Optimization")
	fmt.Println("   • Natural Language Processing")
}
