# Logger Package

Package `logger` cung cấp một hệ thống ghi log đơn giản và linh hoạt, 
hỗ trợ nhiều cấp độ log, ghi log vào nhiều writer (như file hoặc bộ nhớ), và định dạng thời gian tùy chỉnh.

## Tính năng

- Hỗ trợ các cấp độ log: `DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL`.
- Ghi log vào nhiều writer (ví dụ: file, console, buffer).
- Định dạng thời gian tùy chỉnh.
- Hỗ trợ ghi log vào file với khả năng tạo thư mục tự động.
- Dễ dàng mở rộng và tích hợp.

---

## Cài đặt

1. Đảm bảo bạn đã cài đặt Go trên máy.
2. Import package `logger` vào dự án của bạn:

```go
import "path/to/your/project/logger"
```

---

## Sử dụng

### 1. Tạo Logger

Để tạo một logger mới, sử dụng hàm `New()`:

```go
logger := logger.New()
```

### 2. Cấu hình Logger

#### a. Cấp độ log
Bạn có thể thiết lập cấp độ log để kiểm soát các thông điệp được ghi:

```go
logger.SetLevel(logger.INFO) // Chỉ ghi log từ cấp INFO trở lên
```

#### b. Định dạng thời gian
Bạn có thể tùy chỉnh định dạng thời gian:

```go
logger.SetTimeFormat("2006-01-02 15:04:05") // Định dạng thời gian chuẩn
```

#### c. Thêm writer
Logger hỗ trợ ghi log vào nhiều writer. Ví dụ, ghi log vào file và console:

```go
fileWriter, err := logger.NewFileWriter(logger.FileWriterConfig{
    Filename:   "logs/app.log",
    MaxSize:    10, // 10 MB (chưa triển khai)
    MaxBackups: 3,  // Giữ 3 file backup (chưa triển khai)
})
if err != nil {
    log.Fatalf("Failed to create file writer: %v", err)
}

logger.AddWriter(fileWriter) // Ghi log vào file
logger.AddWriter(os.Stdout)  // Ghi log ra console
```

---

### 3. Ghi Log

Sử dụng các phương thức tương ứng với cấp độ log:

```go
logger.Debug("This is a debug message")
logger.Info("This is an info message")
logger.Warn("This is a warning message")
logger.Error("This is an error message")
logger.Fatal("This is a fatal message") // Gọi os.Exit(1)
```

Bạn cũng có thể truyền các tham số định dạng:

```go
logger.Infof("User %s has logged in", "JohnDoe")
```

---

### 4. Ghi Log vào File

Để ghi log vào file, sử dụng `NewFileWriter`:

```go
config := logger.FileWriterConfig{
    Filename:   "logs/app.log",
    MaxSize:    10, // 10 MB (chưa triển khai)
    MaxBackups: 3,  // Giữ 3 file backup (chưa triển khai)
}

fileWriter, err := logger.NewFileWriter(config)
if err != nil {
    log.Fatalf("Failed to create file writer: %v", err)
}

logger.AddWriter(fileWriter)
logger.Info("This log will be written to the file")
```

---

## Kiểm thử

Package đã được kiểm thử với các trường hợp sau:

1. **Kiểm tra cấp độ log**: Đảm bảo chỉ ghi log ở cấp độ phù hợp.
2. **Kiểm tra ghi log vào nhiều writer**: Đảm bảo log được ghi đồng thời vào tất cả các writer.
3. **Kiểm tra định dạng thời gian**: Đảm bảo thời gian được định dạng chính xác.
4. **Kiểm tra ghi log vào file**: Đảm bảo log được ghi vào file và nội dung chính xác.

Chạy các bài kiểm thử bằng lệnh:

```bash
go test ./...
```

---

## Hạn chế

- **Log rotation**: Hiện tại chưa hỗ trợ xoay vòng file log khi đạt kích thước tối đa.
- **Backup management**: Chưa triển khai quản lý số lượng file backup.

---

## Đóng góp

Nếu bạn muốn đóng góp để cải thiện package, vui lòng gửi pull request hoặc mở issue trên repository.

---

## Giấy phép

Package này được phát hành dưới giấy phép MIT. Xem file `LICENSE` để biết thêm chi tiết.