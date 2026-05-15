@echo off
REM Generate Go and Python gRPC code

echo Generating Go gRPC code...
cd /d "%~dp0\.."
mkdir proto\pb 2>nul
protoc --go_out=. --go_opt=module=ai-chat ^
       --go-grpc_out=. --go-grpc_opt=module=ai-chat ^
       -Iproto proto/ai.proto

echo Generating Python gRPC code...
cd /d "%~dp0\..\services\ai"
python -m grpc_tools.protoc -I../../proto --python_out=. --grpc_python_out=. ../../proto/ai.proto

echo Done!
