

# 1) 准备环境（安装代码生成工具）
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install github.com/tinylib/msgp@latest

# FlatBuffers 编译器
#   macOS: brew install flatbuffers
#   Linux: apt-get install flatbuffers-compiler  或到 Github releases 下载 flatc
# SBE 编译器（需要 Java 环境）
#   下载 https://github.com/real-logic/simple-binary-encoding/releases 的 sbe-tool-<version>.jar
#   假设放到 tools/sbe-tool.jar

# 2) 拉依赖

go mod tidy


go get github.com/tinylib/msgp/msgp


# 3) 运行代码生成
make gen      # 或者逐个执行 go generate / flatc / sbe-tool

go generate ./internal/model

protoc --go_out=. --go_opt=paths=source_relative proto/games.proto

flatc --go \
  --gen-onefile \
  --go-namespace fbs \
  -o flatbuffers \
  flatbuffers/games.fbs


 ##java -jar sbe-tool.jar -d ./sbe-out -language Golang schema.xml


# 4) 跑基准（会打印最终报告）
go run ./cmd/bench

