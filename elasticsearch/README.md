# Elasticsearch Demo với Go

Demo đơn giản về cách sử dụng Elasticsearch với Go, bao gồm các thao tác cơ bản như:

- Kết nối với Elasticsearch
- Tạo index với mapping
- Thêm documents
- Tìm kiếm documents
- Lấy document theo ID
- Cập nhật document
- Xóa document

## Yêu cầu

1. **Elasticsearch**: Cần có Elasticsearch đang chạy trên `localhost:9200`
2. **Go**: Phiên bản 1.21 hoặc cao hơn

## Cài đặt Elasticsearch

### Sử dụng Docker (Khuyến nghị):

```bash
# Chạy Elasticsearch với Docker
docker run -d \
  --name elasticsearch \
  -p 9200:9200 \
  -e "discovery.type=single-node" \
  -e "xpack.security.enabled=false" \
  docker.elastic.co/elasticsearch/elasticsearch:8.11.1
```

### Hoặc sử dụng Homebrew (macOS):

```bash
brew install elasticsearch
brew services start elasticsearch
```

## Cách chạy

1. **Clone và di chuyển đến thư mục:**
   ```bash
   cd elasticsearch
   ```

2. **Tải dependencies:**
   ```bash
   go mod tidy
   ```

3. **Chạy demo:**
   ```bash
   go run main.go
   ```

## Cấu trúc Demo

### Document Structure
```go
type Document struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Content     string    `json:"content"`
    Author      string    `json:"author"`
    PublishDate time.Time `json:"publish_date"`
    Tags        []string  `json:"tags"`
}
```

### Các thao tác chính:

1. **Kết nối**: Kiểm tra kết nối với Elasticsearch
2. **Tạo Index**: Tạo index `blog_posts` với mapping định sẵn
3. **Thêm Documents**: Thêm 3 document mẫu về blog posts
4. **Tìm kiếm**: Sử dụng multi-match query để tìm kiếm
5. **Lấy Document**: Lấy document theo ID
6. **Cập nhật**: Cập nhật title và tags của document
7. **Xóa**: Xóa một document

## Kết quả mong đợi

Khi chạy thành công, bạn sẽ thấy output tương tự như:

```
=== Elasticsearch Demo ===

--- Kiểm tra kết nối ---
✅ Kết nối thành công với Elasticsearch 8.11.1

--- Tạo index 'blog_posts' ---
✅ Tạo index 'blog_posts' thành công

--- Thêm documents vào index 'blog_posts' ---
  • Đã thêm document ID: 1 - Title: Giới thiệu về Elasticsearch
  • Đã thêm document ID: 2 - Title: Cách sử dụng Go với Elasticsearch
  • Đã thêm document ID: 3 - Title: Tối ưu hóa hiệu suất Elasticsearch
✅ Đã thêm 3 documents thành công

--- Tìm kiếm documents trong index 'blog_posts' ---
🔍 Tìm thấy 3 kết quả cho từ khóa 'elasticsearch':

1. ID: 1
   Title: Giới thiệu về Elasticsearch
   Author: John Doe

2. ID: 2
   Title: Cách sử dụng Go với Elasticsearch
   Author: Jane Smith

3. ID: 3
   Title: Tối ưu hóa hiệu suất Elasticsearch
   Author: Bob Wilson

=== Demo hoàn thành ===
```

## Troubleshooting

### Lỗi kết nối
- Kiểm tra Elasticsearch có đang chạy không: `curl http://localhost:9200`
- Kiểm tra port 9200 có bị block không

### Lỗi dependencies
- Chạy: `go mod tidy` để tải dependencies

### Lỗi permissions
- Nếu sử dụng Elasticsearch có authentication, uncomment các dòng username/password trong code

## Mở rộng

Bạn có thể mở rộng demo này bằng cách:

- Thêm aggregations
- Sử dụng bulk operations
- Thêm error handling nâng cao
- Implement pagination
- Thêm các loại query phức tạp hơn