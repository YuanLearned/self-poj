"""gRPC test fixtures - direct AI service testing."""

import sys
import os
import pytest

# Add services/ai to path for proto imports
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", "services", "ai"))

GRPC_PORT = int(os.getenv("GRPC_PORT", "50051"))


@pytest.fixture(scope="session")
def grpc_stub():
    """Create a gRPC channel and return AI service stub."""
    import grpc
    import ai_pb2_grpc

    channel = grpc.insecure_channel(f"localhost:{GRPC_PORT}")
    stub = ai_pb2_grpc.AIServiceStub(channel)
    yield stub
    channel.close()


@pytest.fixture(scope="session")
def pb_modules():
    """Return proto message modules."""
    import ai_pb2
    return ai_pb2
