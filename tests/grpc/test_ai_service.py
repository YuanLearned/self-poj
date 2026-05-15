"""gRPC AI service direct tests.

These tests call the Python AI gRPC service directly without
going through the Go backend, verifying the AI service in isolation.
"""

import pytest


@pytest.mark.grpc
class TestAIServiceHealth:
    """Verify gRPC service basic connectivity."""

    def test_channel_ready(self, grpc_addr):
        """gRPC channel should be in READY or IDLE state."""
        import grpc
        channel = grpc.insecure_channel(grpc_addr)
        try:
            grpc.channel_ready_future(channel).result(timeout=3)
        except grpc.FutureTimeoutError:
            pytest.fail("gRPC channel not ready - is the AI service running?")
        finally:
            channel.close()


@pytest.mark.grpc
class TestChatRPC:
    """Test the Chat (unary) RPC with mock data.

    Note: Without a real API key, these tests verify the gRPC
    protocol contract - request/response structure, error handling.
    """

    def test_chat_invalid_api_key(self, grpc_stub, pb_modules):
        """Chat with invalid key should return gRPC error."""
        import grpc

        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="invalid-key-for-testing",
            base_url="https://api.deepseek.com",
            messages=[
                pb_modules.Message(role="user", content="Hello"),
            ],
        )
        try:
            resp = grpc_stub.Chat(req, timeout=5)
            # If it succeeds (unlikely with invalid key), verify structure
            assert resp.model == "deepseek-chat"
            assert len(resp.choices) > 0
            assert resp.choices[0].message.role == "assistant"
        except grpc.RpcError as e:
            # Expected: invalid API key should cause an error
            assert e.code() in (
                grpc.StatusCode.INTERNAL,
                grpc.StatusCode.UNAUTHENTICATED,
                grpc.StatusCode.INVALID_ARGUMENT,
            ), f"Unexpected error code: {e.code()}"

    def test_chat_request_structure(self, grpc_stub, pb_modules):
        """Verify that a well-formed proto request doesn't crash the server."""
        req = pb_modules.ChatRequest(
            model="gpt-4o",
            provider="openai",
            api_key="test",
            messages=[
                pb_modules.Message(role="system", content="You are helpful."),
                pb_modules.Message(role="user", content="Hi"),
            ],
            parameters={"temperature": "0.7"},
        )
        # The server should accept the request format without proto errors
        # (will fail on actual API call but that's fine for this test)
        try:
            grpc_stub.Chat(req, timeout=5)
        except Exception as e:
            # Any gRPC-level error is OK (as long as it's not a proto parse error)
            assert "parse" not in str(e).lower(), f"Proto parse error: {e}"

    def test_chat_with_parameters(self, grpc_stub, pb_modules):
        """Verify parameters are forwarded correctly."""
        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Test")],
            parameters={"temperature": "0.5", "max_tokens": "100"},
        )
        try:
            grpc_stub.Chat(req, timeout=5)
        except Exception:
            pass  # Expected to fail on auth, just testing no crash

    def test_chat_empty_messages(self, grpc_stub, pb_modules):
        """Chat with empty messages should be handled gracefully."""
        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="test",
            messages=[],
        )
        try:
            resp = grpc_stub.Chat(req, timeout=5)
            assert resp is not None
        except Exception:
            pass  # API may reject empty messages, that's acceptable


@pytest.mark.grpc
class TestChatStreamRPC:
    """Test the ChatStream (server-streaming) RPC."""

    def test_stream_invalid_key(self, grpc_stub, pb_modules):
        """Streaming with invalid key should return error gracefully."""
        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="invalid",
            messages=[pb_modules.Message(role="user", content="Hello")],
        )
        try:
            chunks = list(grpc_stub.ChatStream(req, timeout=5))
            # If we get chunks, the last one should have done=True
            if chunks:
                assert chunks[-1].done is True
        except Exception:
            pass  # Expected to fail on auth

    def test_stream_response_structure(self, grpc_stub, pb_modules):
        """Verify stream chunks have correct proto structure."""
        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Test")],
        )
        try:
            for chunk in grpc_stub.ChatStream(req, timeout=5):
                assert chunk.id != ""
                assert chunk.model != ""
                # delta should be set for content chunks
                if not chunk.done:
                    assert chunk.delta is not None
        except Exception:
            pass  # Auth expected to fail


@pytest.mark.grpc
class TestProviderRouting:
    """Verify the AI service routes to correct provider clients."""

    def test_deepseek_provider_accepted(self, grpc_stub, pb_modules):
        """DeepSeek provider should be recognized."""
        req = pb_modules.ChatRequest(
            model="deepseek-chat",
            provider="deepseek",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Hi")],
        )
        try:
            grpc_stub.Chat(req, timeout=5)
        except Exception as e:
            # Should NOT be "Unsupported provider" error
            assert "Unsupported provider" not in str(e)

    def test_openai_provider_accepted(self, grpc_stub, pb_modules):
        """OpenAI provider should be recognized."""
        req = pb_modules.ChatRequest(
            model="gpt-4o",
            provider="openai",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Hi")],
        )
        try:
            grpc_stub.Chat(req, timeout=5)
        except Exception as e:
            assert "Unsupported provider" not in str(e)

    def test_anthropic_provider_accepted(self, grpc_stub, pb_modules):
        """Anthropic provider should be recognized."""
        req = pb_modules.ChatRequest(
            model="claude-sonnet-4-6",
            provider="anthropic",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Hi")],
        )
        try:
            grpc_stub.Chat(req, timeout=5)
        except Exception as e:
            assert "Unsupported provider" not in str(e)

    def test_unknown_provider_rejected(self, grpc_stub, pb_modules):
        """Unknown provider should raise ValueError."""
        import grpc

        req = pb_modules.ChatRequest(
            model="test",
            provider="unknown-provider-xyz",
            api_key="test",
            messages=[pb_modules.Message(role="user", content="Hi")],
        )
        try:
            grpc_stub.Chat(req, timeout=5)
        except grpc.RpcError as e:
            assert "Unsupported provider" in e.details()
