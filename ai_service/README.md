# AI Service

Python gRPC service for AI model inference.

## Setup

```bash
# Create virtual environment
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# Install dependencies
pip install -r requirements.txt

# Generate protobuf code
python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/ai.proto
```

## Run

```bash
python ai_server.py
```

## Environment Variables

- `GRPC_PORT`: gRPC server port (default: 50051)
- `OPENAI_API_KEY`: OpenAI API key
- `ANTHROPIC_API_KEY`: Anthropic API key
- `DEEPSEEK_API_KEY`: DeepSeek API key
