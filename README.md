# Dự án kiểm thử auto-devs

## Giới thiệu

Repository này là một dự án tối giản dùng để kiểm thử khả năng tự động phân tích và triển khai task của `auto-devs`.

## Cách sử dụng

Clone hoặc mở repository để thực hiện các task kiểm thử. Chạy ứng dụng bằng lệnh `go run .`; server lắng nghe tại cổng `8083`.

API `GET http://localhost:8083/info` trả về:

```text
This is a demo repository.
```

## Mục đích kiểm thử

Repository có thể được sử dụng để kiểm tra các task như:

- Tạo hoặc cập nhật tài liệu.
- Thêm file mới.
- Kiểm tra thay đổi trong working tree.
- Xác nhận agent tuân thủ phạm vi của task.
