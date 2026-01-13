package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/graphql-go/graphql"
)

// User struct
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
	Old  int    `json:"old"`
}

// Comment struct - THÊM MỚI
type Comment struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Text   string `json:"text"`
}

// Sample data
var users = []User{
	{ID: "1", Name: "Alice", Age: 25, Old: 25},
	{ID: "2", Name: "Bob", Age: 30},
	{ID: "3", Name: "Charlie", Age: 35},
}

// Sample comments data - THÊM MỚI
var comments = []Comment{
	{ID: "1", UserID: "1", Text: "Great post!"},
	{ID: "2", UserID: "2", Text: "I totally agree!"},
	{ID: "3", UserID: "1", Text: "Thanks for sharing"},
	{ID: "4", UserID: "3", Text: "Nice work!"},
	{ID: "5", UserID: "2", Text: "Awesome!"},
}

// 📊 Counter để track số queries
var queryCounter int

// 🗄️ Simulate database query
func simulateDBQuery(operation string) {
	queryCounter++
	fmt.Printf("🔥 DB Query #%d: %s\n", queryCounter, operation)
}

// GraphQL User Type
var userType = graphql.NewObject(graphql.ObjectConfig{
	Name: "User",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type: graphql.String,
		},
		"name": &graphql.Field{
			Type: graphql.String,
		},
		"age": &graphql.Field{
			Type: graphql.Int,
		},
		// NGUY HIỂM: N+1 Problem!
		"comments": &graphql.Field{
			Type: graphql.NewList(commentType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				// Mỗi user sẽ gọi 1 query riêng để lấy comments!
				user := p.Source.(User)

				// 🔥 NGUYÊN NHÂN N+1: Query riêng cho từng user!
				simulateDBQuery(fmt.Sprintf("SELECT * FROM comments WHERE user_id = '%s'", user.ID))

				var userComments []Comment
				for _, comment := range comments {
					if comment.UserID == user.ID {
						userComments = append(userComments, comment)
					}
				}
				return userComments, nil
			},
		},
	},
})

// GraphQL Comment Type - THÊM MỚI
var commentType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Comment",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type: graphql.String,
		},
		"userId": &graphql.Field{
			Type: graphql.String,
		},
		"text": &graphql.Field{
			Type: graphql.String,
		},
		// NGUY HIỂM: N+1 Problem!
		"user": &graphql.Field{
			Type: userType,
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				// Mỗi comment sẽ gọi 1 query riêng để lấy user!
				comment := p.Source.(Comment)

				// 🔥 NGUYÊN NHÂN N+1: Query riêng cho từng comment!
				simulateDBQuery(fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", comment.UserID))

				for _, user := range users {
					if user.ID == comment.UserID {
						return user, nil
					}
				}
				return nil, nil
			},
		},
	},
})

// Root Query
var queryType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Query",
	Fields: graphql.Fields{
		"user": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id, ok := p.Args["id"].(string)
				if ok {
					for _, user := range users {
						if user.ID == id {
							return user, nil
						}
					}
				}
				return nil, nil
			},
		},
		"users": &graphql.Field{
			Type: graphql.NewList(userType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				// Reset counter cho mỗi query mới
				queryCounter = 0
				fmt.Println("\n🚀 === BẮT ĐẦU QUERY MỚI ===")

				// Query chính để lấy users
				simulateDBQuery("SELECT * FROM users")
				return users, nil
			},
		},
		// THÊM COMMENT QUERIES - KHÔNG CẦN API MỚI!
		"comment": &graphql.Field{
			Type: commentType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id, ok := p.Args["id"].(string)
				if ok {
					for _, comment := range comments {
						if comment.ID == id {
							return comment, nil
						}
					}
				}
				return nil, nil
			},
		},
		"comments": &graphql.Field{
			Type: graphql.NewList(commentType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				return comments, nil
			},
		},
		// NGUY HIỂM: Query có thể gây quá tải!
		"heavyQuery": &graphql.Field{
			Type: graphql.NewList(userType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				fmt.Println("💥 HEAVY QUERY: Loading users with all nested data!")
				return users, nil
			},
		},
	},
})

// Create schema
var schema, _ = graphql.NewSchema(graphql.SchemaConfig{
	Query: queryType,
})

// GraphQL handler
func graphqlHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Only POST method allowed", http.StatusMethodNotAllowed)
		return
	}

	var requestBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query, _ := requestBody["query"].(string)
	result := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: query,
	})

	// Hiển thị tổng số queries sau khi xong
	fmt.Printf("\n📊 === TỔNG KẾT: %d DATABASE QUERIES ===\n", queryCounter)
	if queryCounter > 1 {
		fmt.Printf("⚠️  CẢNH BÁO: Có thể bị N+1 Problem!\n")
	}
	fmt.Println("=" * 50)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/graphql", graphqlHandler)

	// Simple playground endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		playground := `
<!DOCTYPE html>
<html>
<head>
    <title>GraphQL Playground</title>
</head>
<body>
    <h1>GraphQL API - 1 ENDPOINT DUY NHẤT!</h1>
    <p>POST to <a href="/graphql">/graphql</a></p>
    <h2>⚠️ PERFORMANCE EXAMPLES:</h2>
    <pre>
# ✅ Query nhẹ - chỉ lấy data cần thiết
{
  users {
    id
    name
  }
}

# ❌ Query NẶNG - N+1 Problem!
{
  users {
    id
    name
    comments {     # Mỗi user gọi 1 query riêng!
      id
      text
      user {       # Mỗi comment lại gọi 1 query nữa!
        name
      }
    }
  }
}

# 💥 Query CỰC NẶNG - Nested hell!
{
  heavyQuery {
    id
    name
    comments {
      id
      text
      user {
        name
        comments {
          text
        }
      }
    }
  }
}
    </pre>
    <h2>🔥 Tại sao GraphQL nặng:</h2>
    <ul>
        <li><strong>N+1 Problem:</strong> 1 query users + N queries cho comments</li>
        <li><strong>Over-fetching:</strong> Client có thể query quá nhiều data</li>
        <li><strong>Recursive queries:</strong> Có thể tạo vòng lặp vô hạn</li>
        <li><strong>No query optimization:</strong> GraphQL không tự động optimize</li>
        <li><strong>Complex parsing:</strong> Parse GraphQL query phức tạp hơn REST</li>
    </ul>
    <h2>📊 REST vs GraphQL Performance:</h2>
    <pre>
# REST API:
GET /users          → 1 query
GET /users/1/comments → 1 query  
Tổng: 2 queries

# GraphQL (với nested):
{ users { comments { user } } }
→ 1 query users + 3 queries comments + 3 queries users = 7 queries!
    </pre>
</body>
</html>`
		w.Write([]byte(playground))
	})

	fmt.Println("🚀 GraphQL server running on http://localhost:8080")
	fmt.Println("📝 Playground: http://localhost:8080")
	fmt.Println("🔗 GraphQL endpoint: http://localhost:8080/graphql")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
