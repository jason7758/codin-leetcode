.PHONY: test test-all fmt vet new

# Go 缓存目录（解决沙箱环境临时目录权限问题，本地终端也可正常使用）
export GOCACHE := $(CURDIR)/.go-cache
export GOTMPDIR := $(CURDIR)/.go-tmp

# 运行所有题目测试
test-all:
	go test ./...

# 运行单题测试: make test PROBLEM=0001-two-sum
test:
	go test -v ./problems/$(PROBLEM)/...

# 格式化
fmt:
	gofmt -w .

# 静态检查
vet:
	go vet ./...

# 创建新题目脚手架: make new ID=0001 NAME=two-sum
new:
	@bash scripts/new_problem.sh $(ID) $(NAME)
