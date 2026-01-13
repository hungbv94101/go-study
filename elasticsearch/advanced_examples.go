package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// AdvancedExample chứa các ví dụ query phức tạp hơn
type AdvancedExample struct {
	client *elasticsearch.Client
}

// NewAdvancedExample tạo instance mới
func NewAdvancedExample() (*AdvancedExample, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	return &AdvancedExample{client: client}, nil
}

// RunAdvancedExamples chạy các ví dụ nâng cao
func (ae *AdvancedExample) RunAdvancedExamples() error {
	ctx := context.Background()
	indexName := "blog_posts"

	fmt.Println("\n=== Advanced Elasticsearch Examples ===")

	// 1. Bool Query với multiple conditions
	if err := ae.boolQueryExample(ctx, indexName); err != nil {
		return err
	}

	// 2. Aggregations
	if err := ae.aggregationExample(ctx, indexName); err != nil {
		return err
	}

	// 3. Range Query
	if err := ae.rangeQueryExample(ctx, indexName); err != nil {
		return err
	}

	// 4. Fuzzy Search
	if err := ae.fuzzySearchExample(ctx, indexName); err != nil {
		return err
	}

	// 5. Bulk Operations
	if err := ae.bulkOperationExample(ctx, indexName+"_bulk"); err != nil {
		return err
	}

	return nil
}

// boolQueryExample ví dụ về Bool Query
func (ae *AdvancedExample) boolQueryExample(ctx context.Context, indexName string) error {
	fmt.Println("\n--- Bool Query Example ---")

	query := `{
		"query": {
			"bool": {
				"must": [
					{
						"match": {
							"content": "elasticsearch"
						}
					}
				],
				"filter": [
					{
						"terms": {
							"tags": ["tutorial", "programming"]
						}
					}
				],
				"must_not": [
					{
						"match": {
							"author": "Unknown"
						}
					}
				],
				"should": [
					{
						"match": {
							"title": "go"
						}
					}
				]
			}
		},
		"size": 5
	}`

	return ae.executeSearchQuery(ctx, indexName, query, "Bool Query")
}

// aggregationExample ví dụ về Aggregations
func (ae *AdvancedExample) aggregationExample(ctx context.Context, indexName string) error {
	fmt.Println("\n--- Aggregation Example ---")

	query := `{
		"aggs": {
			"authors": {
				"terms": {
					"field": "author",
					"size": 10
				}
			},
			"tags_count": {
				"terms": {
					"field": "tags",
					"size": 5
				}
			},
			"publish_date_range": {
				"date_histogram": {
					"field": "publish_date",
					"calendar_interval": "day"
				}
			}
		},
		"size": 0
	}`

	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, ae.client)
	if err != nil {
		return fmt.Errorf("lỗi search: %v", err)
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode: %v", err)
	}

	// In aggregation results
	if aggs, exists := result["aggregations"]; exists {
		aggsMap := aggs.(map[string]interface{})

		// Authors aggregation
		if authors, exists := aggsMap["authors"]; exists {
			fmt.Println("📊 Top Authors:")
			buckets := authors.(map[string]interface{})["buckets"].([]interface{})
			for _, bucket := range buckets {
				b := bucket.(map[string]interface{})
				fmt.Printf("  • %s: %.0f posts\n", b["key"], b["doc_count"])
			}
		}

		// Tags aggregation
		if tags, exists := aggsMap["tags_count"]; exists {
			fmt.Println("\n📊 Popular Tags:")
			buckets := tags.(map[string]interface{})["buckets"].([]interface{})
			for _, bucket := range buckets {
				b := bucket.(map[string]interface{})
				fmt.Printf("  • %s: %.0f posts\n", b["key"], b["doc_count"])
			}
		}
	}

	return nil
}

// rangeQueryExample ví dụ về Range Query
func (ae *AdvancedExample) rangeQueryExample(ctx context.Context, indexName string) error {
	fmt.Println("\n--- Range Query Example ---")

	query := `{
		"query": {
			"bool": {
				"must": [
					{
						"range": {
							"publish_date": {
								"gte": "now-7d",
								"lte": "now"
							}
						}
					}
				]
			}
		},
		"sort": [
			{
				"publish_date": {
					"order": "desc"
				}
			}
		]
	}`

	return ae.executeSearchQuery(ctx, indexName, query, "Range Query (Last 7 days)")
}

// fuzzySearchExample ví dụ về Fuzzy Search
func (ae *AdvancedExample) fuzzySearchExample(ctx context.Context, indexName string) error {
	fmt.Println("\n--- Fuzzy Search Example ---")

	// Search for "elasticsearh" (typo) - should still find "elasticsearch"
	query := `{
		"query": {
			"fuzzy": {
				"title": {
					"value": "elasticsearh",
					"fuzziness": "AUTO"
				}
			}
		}
	}`

	return ae.executeSearchQuery(ctx, indexName, query, "Fuzzy Search")
}

// bulkOperationExample ví dụ về Bulk Operations
func (ae *AdvancedExample) bulkOperationExample(ctx context.Context, indexName string) error {
	fmt.Println("\n--- Bulk Operation Example ---")

	// Tạo index trước
	mapping := `{
		"mappings": {
			"properties": {
				"title": {"type": "text"},
				"content": {"type": "text"},
				"category": {"type": "keyword"}
			}
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  strings.NewReader(mapping),
	}
	req.Do(ctx, ae.client)

	// Bulk data
	bulkData := `{"index":{"_index":"` + indexName + `","_id":"1"}}
{"title":"Bulk Document 1","content":"This is the first bulk document","category":"tech"}
{"index":{"_index":"` + indexName + `","_id":"2"}}
{"title":"Bulk Document 2","content":"This is the second bulk document","category":"science"}
{"index":{"_index":"` + indexName + `","_id":"3"}}
{"title":"Bulk Document 3","content":"This is the third bulk document","category":"tech"}
{"update":{"_index":"` + indexName + `","_id":"1"}}
{"doc":{"category":"updated_tech"}}
{"delete":{"_index":"` + indexName + `","_id":"3"}}
`

	bulkReq := esapi.BulkRequest{
		Index: indexName,
		Body:  strings.NewReader(bulkData),
	}

	res, err := bulkReq.Do(ctx, ae.client)
	if err != nil {
		return fmt.Errorf("lỗi bulk operation: %v", err)
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode bulk result: %v", err)
	}

	// In kết quả bulk
	items := result["items"].([]interface{})
	fmt.Printf("✅ Bulk operation hoàn thành - %d operations\n", len(items))

	for i, item := range items {
		itemMap := item.(map[string]interface{})
		for operation, details := range itemMap {
			detailsMap := details.(map[string]interface{})
			fmt.Printf("  %d. %s: ID %s - Status: %.0f\n",
				i+1, operation, detailsMap["_id"], detailsMap["status"])
		}
	}

	return nil
}

// executeSearchQuery helper function để thực thi search query
func (ae *AdvancedExample) executeSearchQuery(ctx context.Context, indexName, query, description string) error {
	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, ae.client)
	if err != nil {
		return fmt.Errorf("lỗi search: %v", err)
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("lỗi decode: %v", err)
	}

	// In kết quả
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})["value"].(float64)
	documents := hits["hits"].([]interface{})

	fmt.Printf("🔍 %s - Tìm thấy %.0f kết quả:\n", description, total)

	for i, hit := range documents {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		fmt.Printf("  %d. ID: %s - Title: %s\n",
			i+1, hitMap["_id"], source["title"])
	}

	return nil
}

// Uncomment để chạy advanced examples
/*
func main() {
	fmt.Println("=== Advanced Elasticsearch Examples ===")

	example, err := NewAdvancedExample()
	if err != nil {
		log.Fatalf("Lỗi khởi tạo: %v", err)
	}

	if err := example.RunAdvancedExamples(); err != nil {
		log.Fatalf("Lỗi chạy examples: %v", err)
	}

	fmt.Println("\n=== Advanced Examples hoàn thành ===")
}
*/
