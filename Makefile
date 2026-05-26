.PHONY: run build dev generate clean

# Chạy ứng dụng bình thường (giống npm start)
run:
	go run ./cmd/api/main.go

# Chạy ứng dụng với Hot-Reload (giống npm run dev)
dev:
	air

# Build ra file thực thi
build:
	go build -o api.exe ./cmd/api/main.go

# Sinh lại code GraphQL (chạy khi bạn sửa file schema.graphql)
generate:
	go run github.com/99designs/gqlgen generate

# Dọn dẹp các thư viện thừa
tidy:
	go mod tidy
