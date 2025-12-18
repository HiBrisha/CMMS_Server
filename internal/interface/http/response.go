package http

import (
	"encoding/json"
	"net/http"
)

// writeJSON
// ------------------------------------------------------
// Helper chuẩn để trả JSON response.
// - Set header "Content-Type: application/json"
// - Set HTTP status code
// - Encode data thành JSON và trả về client
//
// Giúp handler gọn hơn, tránh lặp lại code.
func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError
// ------------------------------------------------------
// Helper trả JSON error có cấu trúc thống nhất.
//   - Nhận message lỗi và HTTP status code
//   - Trả về JSON dạng:
//     { "error": "<message>" }
//
// Dùng để chuẩn hóa format lỗi giữa tất cả API.
func writeError(w http.ResponseWriter, msg string, status int) {
	writeJSON(w, map[string]string{"error": msg}, status)
}
