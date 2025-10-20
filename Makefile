PROTOC=protoc
FLATC=flatc
SBE_JAR=tools/sbe-tool-1.36.0.jar
SBE_DEPS=tools/agrona-2.3.0.jar

.PHONY: gen gen-msgp gen-proto gen-fbs gen-sbe

gen: gen-msgp gen-proto gen-fbs gen-sbe

gen-msgp:
	cd internal/model && go generate ./...

gen-proto:
	$(PROTOC) --go_out=. --go_opt=paths=source_relative proto/games.proto

gen-fbs:
	$(FLATC) --go -o flatbuffers flatbuffers/games.fbs

gen-sbe:
	# 生成 Go 代码到 sbe 目录（需要 Java 17+）
	java -Dsbe.output.dir=sbe -Dsbe.target.language=golang -cp "$(SBE_JAR):$(SBE_DEPS)" uk.co.real_logic.sbe.SbeTool sbe/games.xml
