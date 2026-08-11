# Dự án kiểm thử auto-devs

## Giới thiệu

Repository này là một dự án tối giản dùng để kiểm thử khả năng tự động phân tích và triển khai task của `auto-devs`.

## Cách sử dụng

Clone hoặc mở repository để thực hiện các task kiểm thử. Hiện tại dự án chưa có quy trình build, dependency hoặc lệnh chạy ứng dụng cụ thể.

Ứng dụng đã được chạy và có thể truy cập tại cổng `8083` qua địa chỉ `http://localhost:8083`.

## API

### `GET /info`

Trả về thông tin xác nhận đây là repository demo:

```json
{"message":"This is a demo repository"}
```

## Mục đích kiểm thử

Repository có thể được sử dụng để kiểm tra các task như:

- Tạo hoặc cập nhật tài liệu.
- Thêm file mới.
- Kiểm tra thay đổi trong working tree.
- Xác nhận agent tuân thủ phạm vi của task.
