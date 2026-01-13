package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	_ "github.com/go-sql-driver/mysql"
)

// Comment struct đại diện cho comment từ MySQL
type Comment struct {
	ID        int       `json:"id" db:"id"`
	PostID    int       `json:"post_id" db:"post_id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Username  string    `json:"username" db:"username"`
	Content   string    `json:"content" db:"content"`
	Email     string    `json:"email" db:"email"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	Status    string    `json:"status" db:"status"` // active, pending, deleted
}

// CommentSearchService quản lý việc đồng bộ MySQL với Elasticsearch
type CommentSearchService struct {
	mysqlDB   *sql.DB
	esClient  *elasticsearch.Client
	indexName string
}

func main() {
	fmt.Println("=== MySQL + Elasticsearch Comment System ===")

	// Khởi tạo service
	service, err := NewCommentSearchService()
	if err != nil {
		log.Fatalf("Lỗi khởi tạo service: %v", err)
	}
	defer service.mysqlDB.Close()

	// Demo workflow
	if err := service.RunDemo(); err != nil {
		log.Fatalf("Lỗi chạy demo: %v", err)
	}

	fmt.Println("\n=== Demo hoàn thành ===")
}

// NewCommentSearchService khởi tạo service
func NewCommentSearchService() (*CommentSearchService, error) {
	// Kết nối MySQL
	mysqlDB, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/blog_db?parseTime=true")
	if err != nil {
		return nil, fmt.Errorf("lỗi kết nối MySQL: %v", err)
	}

	// Test MySQL connection
	if err := mysqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("lỗi ping MySQL: %v", err)
	}

	// Kết nối Elasticsearch
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}

	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo Elasticsearch client: %v", err)
	}

	return &CommentSearchService{
		mysqlDB:   mysqlDB,
		esClient:  esClient,
		indexName: "comments",
	}, nil
}

// RunDemo chạy demo với workflow thực tế
func (css *CommentSearchService) RunDemo() error {
	ctx := context.Background()

	// 1. Tạo bảng MySQL (nếu chưa có)
	if err := css.createMySQLTable(); err != nil {
		return err
	}

	// 2. Tạo Elasticsearch index
	if err := css.createElasticsearchIndex(ctx); err != nil {
		return err
	}

	// 3. Thêm sample data vào MySQL
	commentIDs, err := css.insertSampleComments()
	if err != nil {
		return err
	}

	// 4. Đồng bộ dữ liệu từ MySQL sang Elasticsearch
	if err := css.syncAllCommentsToElasticsearch(ctx); err != nil {
		return err
	}

	// 5. Tìm kiếm comments
	if err := css.searchComments(ctx, "golang tuyệt vời"); err != nil {
		return err
	}

	// 6. Update comment trong MySQL và sync sang ES
	if err := css.updateComment(ctx, commentIDs[0], "Content đã được cập nhật!"); err != nil {
		return err
	}

	// 7. Xóa comment và sync
	if err := css.deleteComment(ctx, commentIDs[1]); err != nil {
		return err
	}

	// 8. Advanced search với filters
	if err := css.advancedSearch(ctx); err != nil {
		return err
	}

	return nil
}

// createMySQLTable tạo bảng comments trong MySQL
func (css *CommentSearchService) createMySQLTable() error {
	fmt.Println("\n--- Tạo bảng MySQL ---")

	query := `
	CREATE TABLE IF NOT EXISTS comments (
		id INT AUTO_INCREMENT PRIMARY KEY,
		post_id INT NOT NULL,
		user_id INT NOT NULL,
		username VARCHAR(100) NOT NULL,
		email VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		status ENUM('active', 'pending', 'deleted') DEFAULT 'active',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_post_id (post_id),
		INDEX idx_user_id (user_id),
		INDEX idx_status (status),
		INDEX idx_created_at (created_at)
	)`

	_, err := css.mysqlDB.Exec(query)
	if err != nil {
		return fmt.Errorf("lỗi tạo bảng: %v", err)
	}

	fmt.Println("✅ Bảng comments đã sẵn sàng trong MySQL")
	return nil
}

// createElasticsearchIndex tạo index cho comments trong Elasticsearch
func (css *CommentSearchService) createElasticsearchIndex(ctx context.Context) error {
	fmt.Println("\n--- Tạo Elasticsearch Index ---")

	mapping := `{
		"mappings": {
			"properties": {
				"id": {"type": "integer"},
				"post_id": {"type": "integer"},
				"user_id": {"type": "integer"},
				"username": {
					"type": "text",
					"analyzer": "standard",
					"fields": {
						"keyword": {"type": "keyword"}
					}
				},
				"content": {
					"type": "text",
					"analyzer": "standard",
					"search_analyzer": "standard"
				},
				"email": {"type": "keyword"},
				"status": {"type": "keyword"},
				"created_at": {"type": "date"},
				"updated_at": {"type": "date"}
			}
		},
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0,
			"analysis": {
				"analyzer": {
					"vietnamese_analyzer": {
						"type": "standard"
					}
				}
			}
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: css.indexName,
		Body:  strings.NewReader(mapping),
	}

	res, err := req.Do(ctx, css.esClient)
	if err != nil {
		return fmt.Errorf("lỗi tạo index: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 400 {
		return fmt.Errorf("lỗi tạo index: %s", res.Status())
	}

	fmt.Printf("✅ Index '%s' đã sẵn sàng trong Elasticsearch\n", css.indexName)
	return nil
}

// insertSampleComments thêm dữ liệu mẫu vào MySQL
func (css *CommentSearchService) insertSampleComments() ([]int, error) {
	fmt.Println("\n--- Thêm sample comments vào MySQL ---")

	sampleComments := []Comment{
		{
			PostID:   1,
			UserID:   101,
			Username: "nguyenvana",
			Email:    "vana@example.com",
			Content:  "Golang thật sự tuyệt vời! Tôi rất thích cách viết code clean.",
			Status:   "active",
		},
		{
			PostID:   1,
			UserID:   102,
			Username: "tranthib",
			Email:    "thib@example.com",
			Content:  "Elasticsearch rất mạnh cho việc tìm kiếm. Kết hợp với Go thì perfect!",
			Status:   "active",
		},
		{
			PostID:   2,
			UserID:   103,
			Username: "leminhhung",
			Email:    "hung@example.com",
			Content:  "Demo này hay quá, giúp tôi hiểu rõ hơn về search engine.",
			Status:   "active",
		},
		{
			PostID:   2,
			UserID:   104,
			Username: "hoangthilan",
			Email:    "lan@example.com",
			Content:  "Có thể tối ưu performance hơn không? Database lớn thì sao?",
			Status:   "pending",
		},
	}

	var commentIDs []int

	for _, comment := range sampleComments {
		query := `
		INSERT INTO comments (post_id, user_id, username, email, content, status)
		VALUES (?, ?, ?, ?, ?, ?)
		`

		result, err := css.mysqlDB.Exec(query,
			comment.PostID, comment.UserID, comment.Username,
			comment.Email, comment.Content, comment.Status)
		if err != nil {
			return nil, fmt.Errorf("lỗi insert comment: %v", err)
		}

		id, _ := result.LastInsertId()
		commentIDs = append(commentIDs, int(id))
		fmt.Printf("  • Đã thêm comment ID: %d - User: %s\n", id, comment.Username)
	}

	fmt.Printf("✅ Đã thêm %d comments vào MySQL\n", len(sampleComments))
	return commentIDs, nil
}

// syncAllCommentsToElasticsearch đồng bộ tất cả comments từ MySQL sang ES
func (css *CommentSearchService) syncAllCommentsToElasticsearch(ctx context.Context) error {
	fmt.Println("\n--- Đồng bộ MySQL → Elasticsearch ---")

	// Lấy tất cả comments từ MySQL
	query := `
	SELECT id, post_id, user_id, username, email, content, status, created_at, updated_at
	FROM comments 
	WHERE status IN ('active', 'pending')
	ORDER BY created_at DESC
	`

	rows, err := css.mysqlDB.Query(query)
	if err != nil {
		return fmt.Errorf("lỗi query MySQL: %v", err)
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.UserID,
			&comment.Username, &comment.Email, &comment.Content,
			&comment.Status, &comment.CreatedAt, &comment.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("lỗi scan row: %v", err)
		}
		comments = append(comments, comment)
	}

	// Sync từng comment sang Elasticsearch
	for _, comment := range comments {
		if err := css.indexCommentToElasticsearch(ctx, comment); err != nil {
			return fmt.Errorf("lỗi index comment %d: %v", comment.ID, err)
		}
	}

	fmt.Printf("✅ Đã sync %d comments từ MySQL sang Elasticsearch\n", len(comments))
	return nil
}

// indexCommentToElasticsearch đưa một comment vào ES index
func (css *CommentSearchService) indexCommentToElasticsearch(ctx context.Context, comment Comment) error {
	data, err := json.Marshal(comment)
	if err != nil {
		return fmt.Errorf("lỗi marshal comment: %v", err)
	}

	req := esapi.IndexRequest{
		Index:      css.indexName,
		DocumentID: fmt.Sprintf("%d", comment.ID),
		Body:       bytes.NewReader(data),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, css.esClient)
	if err != nil {
		return fmt.Errorf("lỗi index document: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi index document: %s", res.Status())
	}

	return nil
}

// searchComments tìm kiếm comments trong Elasticsearch
func (css *CommentSearchService) searchComments(ctx context.Context, searchTerm string) error {
	fmt.Printf("\n--- Tìm kiếm: '%s' ---\n", searchTerm)

	query := fmt.Sprintf(`{
		"query": {
			"bool": {
				"must": [
					{
						"multi_match": {
							"query": "%s",
							"fields": ["content^2", "username"]
						}
					}
				],
				"filter": [
					{
						"term": {
							"status": "active"
						}
					}
				]
			}
		},
		"highlight": {
			"fields": {
				"content": {},
				"username": {}
			}
		},
		"sort": [
			{"created_at": {"order": "desc"}}
		],
		"size": 10
	}`, searchTerm)

	req := esapi.SearchRequest{
		Index: []string{css.indexName},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, css.esClient)
	if err != nil {
		return fmt.Errorf("lỗi search: %v", err)
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode result: %v", err)
	}

	// In kết quả
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)
	documents := hits["hits"].([]interface{})

	fmt.Printf("🔍 Tìm thấy %.0f kết quả:\n", total)

	for i, hit := range documents {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		fmt.Printf("\n%d. Comment ID: %s\n", i+1, hitMap["_id"])
		fmt.Printf("   User: %s (Post ID: %.0f)\n", source["username"], source["post_id"])
		fmt.Printf("   Content: %s\n", source["content"])

		// Hiển thị highlight
		if highlight, exists := hitMap["highlight"]; exists {
			highlightMap := highlight.(map[string]interface{})
			if contentHL, exists := highlightMap["content"]; exists {
				fmt.Printf("   💡 Highlighted: %s\n", contentHL.([]interface{})[0])
			}
		}
	}

	return nil
}

// updateComment cập nhật comment trong MySQL và sync sang ES
func (css *CommentSearchService) updateComment(ctx context.Context, commentID int, newContent string) error {
	fmt.Printf("\n--- Cập nhật comment ID: %d ---\n", commentID)

	// 1. Update trong MySQL
	query := `UPDATE comments SET content = ?, updated_at = NOW() WHERE id = ?`
	_, err := css.mysqlDB.Exec(query, newContent, commentID)
	if err != nil {
		return fmt.Errorf("lỗi update MySQL: %v", err)
	}

	// 2. Lấy comment đã update từ MySQL
	var comment Comment
	selectQuery := `
	SELECT id, post_id, user_id, username, email, content, status, created_at, updated_at
	FROM comments WHERE id = ?
	`
	err = css.mysqlDB.QueryRow(selectQuery, commentID).Scan(
		&comment.ID, &comment.PostID, &comment.UserID,
		&comment.Username, &comment.Email, &comment.Content,
		&comment.Status, &comment.CreatedAt, &comment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("lỗi get updated comment: %v", err)
	}

	// 3. Sync sang Elasticsearch
	if err := css.indexCommentToElasticsearch(ctx, comment); err != nil {
		return fmt.Errorf("lỗi sync updated comment: %v", err)
	}

	fmt.Printf("✅ Đã cập nhật comment ID: %d trong cả MySQL và Elasticsearch\n", commentID)
	return nil
}

// deleteComment xóa comment (soft delete) và sync sang ES
func (css *CommentSearchService) deleteComment(ctx context.Context, commentID int) error {
	fmt.Printf("\n--- Xóa comment ID: %d ---\n", commentID)

	// 1. Soft delete trong MySQL
	query := `UPDATE comments SET status = 'deleted', updated_at = NOW() WHERE id = ?`
	_, err := css.mysqlDB.Exec(query, commentID)
	if err != nil {
		return fmt.Errorf("lỗi delete MySQL: %v", err)
	}

	// 2. Xóa khỏi Elasticsearch index
	req := esapi.DeleteRequest{
		Index:      css.indexName,
		DocumentID: fmt.Sprintf("%d", commentID),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, css.esClient)
	if err != nil {
		return fmt.Errorf("lỗi delete từ ES: %v", err)
	}
	defer res.Body.Close()

	fmt.Printf("✅ Đã xóa comment ID: %d khỏi cả MySQL và Elasticsearch\n", commentID)
	return nil
}

// advancedSearch demo advanced search với filters
func (css *CommentSearchService) advancedSearch(ctx context.Context) error {
	fmt.Println("\n--- Advanced Search: Comments của user cụ thể ---")

	query := `{
		"query": {
			"bool": {
				"must": [
					{
						"match": {
							"username": "nguyenvana"
						}
					}
				],
				"filter": [
					{
						"range": {
							"created_at": {
								"gte": "now-7d"
							}
						}
					}
				]
			}
		},
		"aggs": {
			"posts": {
				"terms": {
					"field": "post_id",
					"size": 10
				}
			}
		}
	}`

	req := esapi.SearchRequest{
		Index: []string{css.indexName},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, css.esClient)
	if err != nil {
		return fmt.Errorf("lỗi advanced search: %v", err)
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode result: %v", err)
	}

	// In kết quả
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)

	fmt.Printf("🔍 Tìm thấy %.0f comments của user 'nguyenvana' trong 7 ngày qua\n", total)

	// In aggregation - comments per post
	if aggs, exists := result["aggregations"]; exists {
		aggsMap := aggs.(map[string]interface{})
		if posts, exists := aggsMap["posts"]; exists {
			fmt.Println("\n📊 Comments per Post:")
			buckets := posts.(map[string]interface{})["buckets"].([]interface{})
			for _, bucket := range buckets {
				b := bucket.(map[string]interface{})
				fmt.Printf("  • Post ID %.0f: %.0f comments\n", b["key"], b["doc_count"])
			}
		}
	}

	return nil
}
