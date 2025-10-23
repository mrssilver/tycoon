



# 🎩 富翁大亨游戏优化构建系统
#🔧 Makefile (Makefile)
# 版本: 2.0
# 作者: AI助手
# 日期: $(shell date +%Y-%m-%d)

# 🛠 配置变量
GO := go
GOFLAGS := -ldflags="-s -w -X main.Version=$(VERSION)" -trimpath
GAME_NAME := millionaire_tycoon
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo v0.0.0)
BUILD_DIR := build
TEST_DIR := test_output
PROFILE_DIR := profiles
BENCH_DIR := benchmarks
DIST_DIR := dist
COVERAGE_DIR := coverage
PGO_FILE := $(PROFILE_DIR)/default.pgo

# 🎯 默认目标
.PHONY: all
all: build test

# 🔨 编译游戏 (使用PGO优化)
.PHONY: build
build: $(PGO_FILE) $(BUILD_DIR)/$(GAME_NAME)

$(BUILD_DIR)/$(GAME_NAME): *.go
	@echo "🚀 编译富翁大亨游戏 (PGO优化)..."
	@mkdir -p $(BUILD_DIR)
	@$(GO) build $(GOFLAGS) -pgo=$(PGO_FILE) -o $@ .
	@echo "✅ 编译成功！游戏可执行文件: $@"
	@echo "📦 版本: $(VERSION)"

# 📊 生成PGO配置文件
$(PGO_FILE): profile-cpu
	@echo "🔧 生成PGO配置文件: $@"
	@mv $(PROFILE_DIR)/cpuprofile.out $@

# 🎮 运行游戏
.PHONY: run
run: build
	@echo "🎮 运行富翁大亨游戏..."
	@$(BUILD_DIR)/$(GAME_NAME)

# 🧪 运行单元测试
.PHONY: test
test: unit-test

# 🧪 运行单元测试并生成覆盖率报告
.PHONY: unit-test
unit-test:
	@echo "🧪 运行单元测试..."
	@mkdir -p $(COVERAGE_DIR)
	@$(GO) test -v -cover -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	@$(GO) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "📊 覆盖率报告: $(COVERAGE_DIR)/coverage.html"

# ⏱️ 运行基准测试
.PHONY: bench
bench:
	@echo "⏱️ 运行基准测试..."
	@mkdir -p $(BENCH_DIR)
	@$(GO) test -bench=. -benchmem -run=^Benchmark -count=5 -cpuprofile=$(PROFILE_DIR)/bench_cpu.out -memprofile=$(PROFILE_DIR)/bench_mem.out | tee $(BENCH_DIR)/benchmarks.txt
	@echo "📈 基准测试结果保存到: $(BENCH_DIR)/benchmarks.txt"

# 🔥 生成CPU剖析
.PHONY: profile-cpu
profile-cpu:
	@echo "🔥 生成CPU剖析..."
	@mkdir -p $(PROFILE_DIR)
	@$(GO) test -run=TestCPUProfile -cpuprofile=$(PROFILE_DIR)/cpuprofile.out

# 💾 生成内存剖析
.PHONY: profile-mem
profile-mem:
	@echo "💾 生成内存剖析..."
	@mkdir -p $(PROFILE_DIR)
	@$(GO) test -run=TestMemoryProfile -memprofile=$(PROFILE_DIR)/memprofile.out

# 🔍 分析CPU剖析
.PHONY: analyze-cpu
analyze-cpu: profile-cpu
	@echo "🔍 分析CPU剖析..."
	@go tool pprof -http=:8080 $(PROFILE_DIR)/cpuprofile.out

# 🔍 分析内存剖析
.PHONY: analyze-mem
analyze-mem: profile-mem
	@echo "🔍 分析内存剖析..."
	@go tool pprof -alloc_space -http=:8080 $(PROFILE_DIR)/memprofile.out

# 📊 火焰图分析
.PHONY: flamegraph
flamegraph: profile-cpu
	@echo "📊 生成火焰图..."
	@go tool pprof -png -output $(PROFILE_DIR)/flamegraph.png $(PROFILE_DIR)/cpuprofile.out
	@echo "🔥 火焰图保存到: $(PROFILE_DIR)/flamegraph.png"

# 📝 性能报告
.PHONY: report
report: bench profile-cpu profile-mem flamegraph
	@echo "📝 生成性能报告..."
	@echo "# 🎩 富翁大亨游戏性能报告" > $(PROFILE_DIR)/performance_report.md
	@echo "生成时间: $(shell date)" >> $(PROFILE_DIR)/performance_report.md
	@echo "版本: $(VERSION)" >> $(PROFILE_DIR)/performance_report.md
	@echo "\n## ⏱️ 基准测试结果" >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@cat $(BENCH_DIR)/benchmarks.txt >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@echo "\n## 🔥 CPU剖析热点" >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@go tool pprof -top $(PROFILE_DIR)/cpuprofile.out >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@echo "\n## 💾 内存剖析热点" >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@go tool pprof -top -alloc_space $(PROFILE_DIR)/memprofile.out >> $(PROFILE_DIR)/performance_report.md
	@echo "\`\`\`" >> $(PROFILE_DIR)/performance_report.md
	@echo "\n## 📊 火焰图" >> $(PROFILE_DIR)/performance_report.md
	@echo "![Flamegraph](flamegraph.png)" >> $(PROFILE_DIR)/performance_report.md
	@echo "性能报告保存到: $(PROFILE_DIR)/performance_report.md"

# 📦 打包发布版本
.PHONY: dist
dist: build-all
	@echo "📦 打包发布版本..."
	@mkdir -p $(DIST_DIR)
	@# 🪟 Windows
	@zip -j $(DIST_DIR)/$(GAME_NAME)_$(VERSION)_windows.zip $(BUILD_DIR)/$(GAME_NAME).exe README.md LICENSE
	@# 🍎 macOS
	@zip -j $(DIST_DIR)/$(GAME_NAME)_$(VERSION)_macos.zip $(BUILD_DIR)/$(GAME_NAME)_mac_arm $(BUILD_DIR)/$(GAME_NAME)_mac_intel README.md LICENSE
	@# 🐧 Linux
	@tar czvf $(DIST_DIR)/$(GAME_NAME)_$(VERSION)_linux.tar.gz -C $(BUILD_DIR) $(GAME_NAME)_linux README.md LICENSE
	@echo "🎁 发布包已创建在 $(DIST_DIR) 目录"

# 🌐 编译所有平台版本
.PHONY: build-all
build-all: build-windows build-macos build-linux

build-windows:
	@echo "🪟 编译Windows版本..."
	@GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) -pgo=$(PGO_FILE) -o $(BUILD_DIR)/$(GAME_NAME).exe .

build-macos:
	@echo "🍎 编译macOS版本..."
	@GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) -pgo=$(PGO_FILE) -o $(BUILD_DIR)/$(GAME_NAME)_mac_arm .
	@GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) -pgo=$(PGO_FILE) -o $(BUILD_DIR)/$(GAME_NAME)_mac_intel .

build-linux:
	@echo "🐧 编译Linux版本..."
	@GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -pgo=$(PGO_FILE) -o $(BUILD_DIR)/$(GAME_NAME)_linux .

# 🧹 清理构建文件
.PHONY: clean
clean:
	@echo "🧹 清理构建文件..."
	@rm -rf $(BUILD_DIR) $(TEST_DIR) $(DIST_DIR) $(PROFILE_DIR) $(BENCH_DIR) $(COVERAGE_DIR)
	@echo "✅ 清理完成"

# ❓ 帮助信息
.PHONY: help
help:
	@echo "🎩 富翁大亨游戏优化构建系统"
	@echo "可用命令:"
	@echo "  make all          # 编译并测试游戏 (默认)"
	@echo "  make build        # 编译游戏 (PGO优化)"
	@echo "  make run          # 运行游戏"
	@echo "  make test         # 运行单元测试并生成覆盖率报告"
	@echo "  make bench        # 运行基准测试"
	@echo "  make profile-cpu  # 生成CPU剖析"
	@echo "  make profile-mem  # 生成内存剖析"
	@echo "  make analyze-cpu  # 分析CPU剖析 (Web界面)"
	@echo "  make analyze-mem  # 分析内存剖析 (Web界面)"
	@echo "  make flamegraph   # 生成火焰图"
	@echo "  make report       # 生成完整性能报告"
	@echo "  make dist         # 打包发布版本"
	@echo "  make clean        # 清理构建文件"
	@echo "  make help         # 显示帮助信息"

# 🛡 确保即使出错也继续执行后续目标
.KEEP_GOING:
