# AI Service

Python gRPC service providing unified AI model inference across multiple providers.

## Supported Providers

| Provider | Models | Auth |
|----------|--------|------|
| **OpenAI** | GPT-4o, GPT-4, GPT-3.5, etc. | API Key |
| **Anthropic** | Claude Opus, Sonnet, Haiku | API Key |
| **DeepSeek** | DeepSeek-V3, DeepSeek-R1 | API Key |

## Architecture

```
Go Backend
    │
    │ gRPC (ai.proto)
    ▼
┌─────────────────────┐
│   AIServiceServicer │
│   (ai_server.py)    │
├─────────────────────┤
│  OpenAI Client      │──── HTTP ──► api.openai.com
│  Anthropic Client   │──── HTTP ──► api.anthropic.com
│  DeepSeek Client    │──── HTTP ──► api.deepseek.com
└─────────────────────┘
```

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

The server starts on port 50051 by default.

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GRPC_PORT` | gRPC server port | `50051` |
| `OPENAI_API_KEY` | OpenAI API key | - |
| `ANTHROPIC_API_KEY` | Anthropic API key | - |
| `DEEPSEEK_API_KEY` | DeepSeek API key | - |

## API

### Chat

Unary RPC for complete chat completion.

**Request:** model, provider, api_key, messages, parameters
**Response:** Complete chat response with usage stats

### ChatStream

Server-streaming RPC for real-time token generation.

**Request:** Same as Chat
**Response:** Stream of ChatStreamResponse chunks, ending with `done: true`

## Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| grpcio | >=1.59.0 | gRPC framework |
| grpcio-tools | >=1.59.0 | Protobuf code generation |
| openai | >=1.3.0 | OpenAI API client |
| anthropic | >=0.7.0 | Anthropic API client |
| pydantic | >=2.0.0 | Data validation |
| python-dotenv | >=1.0.0 | Environment variable loading |

## Adding a New Provider

1. Add the provider's SDK to `requirements.txt`
2. Add a new branch in `_get_client()` in `ai_server.py`
3. Add provider-specific logic in `Chat()` and `ChatStream()` if needed
4. Update the provider list in this README

## Docker

```bash
# Build
docker build -t ai-service .

# Run
docker run -p 50051:50051 ai-service
```
