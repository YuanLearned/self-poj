@echo off
REM Generate Go and Python gRPC code

echo Generating Go gRPC code...
cd /d "%~dp0\..\backend"
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
mkdir proto\pb 2>nul
protoc --go_out=. --go_opt=module=gin-demo ^
       --go-grpc_out=. --go-grpc_opt=module=gin-demo ^
       -I../proto ../proto/ai.proto

echo Generating Python gRPC code...
cd /d "%~dp0\..\ai_service"
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto

echo Done!
