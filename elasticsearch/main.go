package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// Document struct để đại diện cho một document trong Elasticsearch
type Document struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Author      string    `json:"author"`
	PublishDate time.Time `json:"publish_date"`
	Tags        []string  `json:"tags"`
}

// ElasticsearchDemo struct để chứa client
type ElasticsearchDemo struct {
	client *elasticsearch.Client
}

func main() {
	fmt.Println("=== Elasticsearch Demo ===")

	// Khởi tạo demo
	demo, err := NewElasticsearchDemo()
	if err != nil {
		log.Fatalf("Lỗi khi khởi tạo Elasticsearch client: %v", err)
	}

	// Chạy demo
	if err := demo.RunDemo(); err != nil {
		log.Fatalf("Lỗi khi chạy demo: %v", err)
	}

	fmt.Println("\n=== Demo hoàn thành ===")
}

// NewElasticsearchDemo khởi tạo một instance mới của ElasticsearchDemo
func NewElasticsearchDemo() (*ElasticsearchDemo, error) {
	// Cấu hình Elasticsearch client
	cfg := elasticsearch.Config{
		Addresses: []string{
			"http://localhost:9200",
		},
		// Username: "elastic",     // Uncomment nếu có authentication
		// Password: "password",    // Uncomment nếu có authentication
	}

	// Tạo client
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo client: %v", err)
	}

	return &ElasticsearchDemo{client: client}, nil
}

// RunDemo chạy các demo cơ bản
func (ed *ElasticsearchDemo) RunDemo() error {
	ctx := context.Background()

	// 1. Kiểm tra kết nối
	if err := ed.checkConnection(ctx); err != nil {
		return err
	}

	// 2. Tạo index
	if err := ed.createIndex(ctx, "blog_posts"); err != nil {
		return err
	}

	// 3. Thêm documents
	if err := ed.addSampleDocuments(ctx, "blog_posts"); err != nil {
		return err
	}

	// 4. Tìm kiếm documents
	if err := ed.searchDocuments(ctx, "blog_posts"); err != nil {
		return err
	}

	// 5. Lấy document theo ID
	if err := ed.getDocumentByID(ctx, "blog_posts", "1"); err != nil {
		return err
	}

	// 6. Update document
	if err := ed.updateDocument(ctx, "blog_posts", "1"); err != nil {
		return err
	}

	// 7. Xóa document
	if err := ed.deleteDocument(ctx, "blog_posts", "3"); err != nil {
		return err
	}

	return nil
}

// checkConnection kiểm tra kết nối với Elasticsearch
func (ed *ElasticsearchDemo) checkConnection(ctx context.Context) error {
	fmt.Println("\n--- Kiểm tra kết nối ---")

	res, err := ed.client.Info()
	if err != nil {
		return fmt.Errorf("lỗi kết nối: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi response: %s", res.Status())
	}

	var info map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&info); err != nil {
		return fmt.Errorf("lỗi decode response: %v", err)
	}

	fmt.Printf("✅ Kết nối thành công với Elasticsearch %s\n", info["version"].(map[string]interface{})["number"])
	return nil
}

// createIndex tạo một index mới
func (ed *ElasticsearchDemo) createIndex(ctx context.Context, indexName string) error {
	fmt.Printf("\n--- Tạo index '%s' ---\n", indexName)

	// Mapping cho index
	mapping := `{
		"mappings": {
			"properties": {
				"title": {
					"type": "text",
					"analyzer": "standard"
				},
				"content": {
					"type": "text",
					"analyzer": "standard"
				},
				"author": {
					"type": "keyword"
				},
				"publish_date": {
					"type": "date"
				},
				"tags": {
					"type": "keyword"
				}
			}
		},
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  strings.NewReader(mapping),
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi tạo index: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		if res.StatusCode == 400 {
			fmt.Printf("⚠️  Index '%s' đã tồn tại\n", indexName)
			return nil
		}
		return fmt.Errorf("lỗi tạo index: %s", res.Status())
	}

	fmt.Printf("✅ Tạo index '%s' thành công\n", indexName)
	return nil
}

// addSampleDocuments thêm một số document mẫu
func (ed *ElasticsearchDemo) addSampleDocuments(ctx context.Context, indexName string) error {
	fmt.Printf("\n--- Thêm documents vào index '%s' ---\n", indexName)

	documents := []Document{
		{
			ID:          "1",
			Title:       "Giới thiệu về Elasticsearch",
			Content:     "Elasticsearch là một search engine mạnh mẽ được xây dựng trên Apache Lucene.",
			Author:      "John Doe",
			PublishDate: time.Now().AddDate(0, 0, -1),
			Tags:        []string{"elasticsearch", "search", "tutorial"},
		},
		{
			ID:          "2",
			Title:       "Cách sử dụng Go với Elasticsearch",
			Content:     "Trong bài viết này, chúng ta sẽ học cách tích hợp Go với Elasticsearch để xây dựng ứng dụng tìm kiếm.",
			Author:      "Jane Smith",
			PublishDate: time.Now().AddDate(0, 0, -2),
			Tags:        []string{"golang", "elasticsearch", "programming"},
		},
		{
			ID:          "3",
			Title:       "Tối ưu hóa hiệu suất Elasticsearch",
			Content:     "Các kỹ thuật và best practices để tối ưu hóa hiệu suất của Elasticsearch cluster.",
			Author:      "Bob Wilson",
			PublishDate: time.Now().AddDate(0, 0, -3),
			Tags:        []string{"elasticsearch", "performance", "optimization"},
		},
	}

	for _, doc := range documents {
		if err := ed.indexDocument(ctx, indexName, doc.ID, doc); err != nil {
			return err
		}
	}

	fmt.Printf("✅ Đã thêm %d documents thành công\n", len(documents))
	return nil
}

// indexDocument thêm một document vào index
func (ed *ElasticsearchDemo) indexDocument(ctx context.Context, indexName, docID string, doc Document) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("lỗi marshal document: %v", err)
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: docID,
		Body:       bytes.NewReader(data),
		Refresh:    "true", // Refresh ngay để có thể search
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi index document: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi index document: %s", res.Status())
	}

	fmt.Printf("  • Đã thêm document ID: %s - Title: %s\n", docID, doc.Title)
	return nil
}

// searchDocuments thực hiện tìm kiếm documents
func (ed *ElasticsearchDemo) searchDocuments(ctx context.Context, indexName string) error {
	fmt.Printf("\n--- Tìm kiếm documents trong index '%s' ---\n", indexName)

	// Query tìm kiếm
	query := `{
		"query": {
			"multi_match": {
				"query": "elasticsearch",
				"fields": ["title^2", "content"]
			}
		},
		"highlight": {
			"fields": {
				"title": {},
				"content": {}
			}
		},
		"sort": [
			{
				"publish_date": {
					"order": "desc"
				}
			}
		],
		"size": 10
	}`

	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi search: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi search: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode search result: %v", err)
	}

	// In kết quả tìm kiếm
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)
	documents := hits["hits"].([]interface{})

	fmt.Printf("🔍 Tìm thấy %.0f kết quả cho từ khóa 'elasticsearch':\n", total)

	for i, hit := range documents {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		fmt.Printf("\n%d. ID: %s\n", i+1, hitMap["_id"])
		fmt.Printf("   Title: %s\n", source["title"])
		fmt.Printf("   Author: %s\n", source["author"])

		// In highlight nếu có
		if highlight, exists := hitMap["highlight"]; exists {
			highlightMap := highlight.(map[string]interface{})
			if titleHL, exists := highlightMap["title"]; exists {
				fmt.Printf("   Highlighted Title: %s\n", titleHL.([]interface{})[0])
			}
		}
	}

	return nil
}

// getDocumentByID lấy document theo ID
func (ed *ElasticsearchDemo) getDocumentByID(ctx context.Context, indexName, docID string) error {
	fmt.Printf("\n--- Lấy document theo ID '%s' ---\n", docID)

	req := esapi.GetRequest{
		Index:      indexName,
		DocumentID: docID,
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi get document: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi get document: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode get result: %v", err)
	}

	source := result["_source"].(map[string]interface{})
	fmt.Printf("📄 Document ID: %s\n", docID)
	fmt.Printf("   Title: %s\n", source["title"])
	fmt.Printf("   Author: %s\n", source["author"])
	fmt.Printf("   Content: %s\n", source["content"])

	return nil
}

// updateDocument cập nhật document
func (ed *ElasticsearchDemo) updateDocument(ctx context.Context, indexName, docID string) error {
	fmt.Printf("\n--- Cập nhật document ID '%s' ---\n", docID)

	updateDoc := `{
		"doc": {
			"title": "Giới thiệu về Elasticsearch (Đã cập nhật)",
			"tags": ["elasticsearch", "search", "tutorial", "updated"]
		}
	}`

	req := esapi.UpdateRequest{
		Index:      indexName,
		DocumentID: docID,
		Body:       strings.NewReader(updateDoc),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi update document: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi update document: %s", res.Status())
	}

	fmt.Printf("✅ Đã cập nhật document ID: %s\n", docID)
	return nil
}

// deleteDocument xóa document
func (ed *ElasticsearchDemo) deleteDocument(ctx context.Context, indexName, docID string) error {
	fmt.Printf("\n--- Xóa document ID '%s' ---\n", docID)

	req := esapi.DeleteRequest{
		Index:      indexName,
		DocumentID: docID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, ed.client)
	if err != nil {
		return fmt.Errorf("lỗi delete document: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("lỗi delete document: %s", res.Status())
	}

	fmt.Printf("✅ Đã xóa document ID: %s\n", docID)
	return nil
}
