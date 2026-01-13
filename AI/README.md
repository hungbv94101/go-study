# 🤖 Simple AI Demos in Go

Các demo AI đơn giản được viết bằng Go để hiểu các khái niệm cơ bản về AI.

## 🚀 Demos có sẵn

### 1. Neural Network & Machine Learning (`main.go`)
- **XOR Logic Gate**: AI học cách thực hiện phép XOR
- **Classification**: Phân loại điểm trên/dưới đường thẳng  
- **Sentiment Analysis**: Phân tích cảm xúc đơn giản

### 2. AI Chatbot (`chatbot.go`)  
- Chatbot đơn giản với pattern matching
- Có thể trò chuyện về AI và cảm xúc
- Demo tương tác thời gian thực

## 🎯 Cách chạy

```bash
# Chạy Neural Network demos
go run main.go

# Chạy AI Chatbot
go run chatbot.go
```

## 🧠 AI Concepts được demo

### Machine Learning Basics
- **Perceptron**: Neural network đơn giản nhất
- **Training**: Quá trình AI học từ dữ liệu
- **Gradient Descent**: Thuật toán tối ưu hóa
- **Activation Function**: Sigmoid function

### Natural Language Processing  
- **Pattern Matching**: Nhận diện mẫu trong text
- **Sentiment Analysis**: Phân tích cảm xúc
- **Response Generation**: Tạo câu trả lời

## 📊 Output mẫu

```
=== 🤖 AI Demo: XOR Logic Gate ===
Training AI to learn XOR function...
🚀 Starting AI Training...
Epoch 0: Average Error = 0.2451
Epoch 100: Average Error = 0.1203
...
✅ Training completed!

🧪 Testing trained AI:
Input: [0, 0] → AI Prediction: 0.0234 → Expected: 0
Input: [0, 1] → AI Prediction: 0.9456 → Expected: 1
Input: [1, 0] → AI Prediction: 0.9123 → Expected: 1  
Input: [1, 1] → AI Prediction: 0.0567 → Expected: 0
```

## 🔥 Key Features

### Neural Network
- ✅ Tự implement từ đầu (no libraries)
- ✅ Forward propagation
- ✅ Backpropagation learning
- ✅ Real-time training visualization

### Chatbot
- ✅ Pattern-based responses
- ✅ Multiple response variations
- ✅ Emotion recognition
- ✅ Interactive chat mode

## 🎓 Learning Points

1. **AI không phải magic** - chỉ là math + data
2. **Training process** - AI học qua trial & error
3. **Pattern recognition** - core của AI
4. **Limitations** - AI chỉ giỏi những gì được train

## 🚀 Mở rộng

Có thể thêm:
- OpenAI API integration
- Convolutional Neural Networks
- Natural Language Understanding
- Computer Vision demos
- Reinforcement Learning

---

💡 **Mục đích**: Hiểu AI concepts cơ bản qua code đơn giản, không phụ thuộc external libraries phức tạp.