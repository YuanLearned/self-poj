import grpc
from concurrent import futures
import time
import json
import logging
import os
from typing import List, Dict, Any
from openai import OpenAI
import anthropic

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

try:
    import ai_pb2
    import ai_pb2_grpc
except ImportError:
    logger.warning("ai_pb2 modules not found. Run protoc to generate.")
    ai_pb2 = None
    ai_pb2_grpc = None


class AIServiceServicer:
    """AI Service gRPC implementation."""

    def __init__(self):
        self.clients = {}

    def _get_client(self, provider: str, api_key: str, base_url: str = None):
        """Get or create AI client for provider."""
        cache_key = f"{provider}:{api_key}"

        if cache_key not in self.clients:
            if provider == "openai":
                self.clients[cache_key] = OpenAI(
                    api_key=api_key,
                    base_url=base_url if base_url else None
                )
            elif provider == "deepseek":
                self.clients[cache_key] = OpenAI(
                    api_key=api_key,
                    base_url=base_url if base_url else "https://api.deepseek.com"
                )
            elif provider == "anthropic":
                self.clients[cache_key] = anthropic.Anthropic(
                    api_key=api_key
                )
            else:
                raise ValueError(f"Unsupported provider: {provider}")

        return self.clients[cache_key]

    def _convert_messages(self, messages: List) -> List[Dict]:
        """Convert proto messages to dict format."""
        return [{"role": msg.role, "content": msg.content} for msg in messages]

    def Chat(self, request, context):
        """Handle chat completion request."""
        try:
            logger.info(f"Chat request - model: {request.model}, provider: {request.provider}")

            client = self._get_client(
                request.provider,
                request.api_key,
                request.base_url if request.base_url else None
            )

            messages = self._convert_messages(request.messages)
            params = dict(request.parameters) if request.parameters else {}

            if request.provider == "anthropic":
                response = client.messages.create(
                    model=request.model,
                    messages=messages,
                    **params
                )

                return ai_pb2.ChatResponse(
                    id=response.id,
                    object="chat.completion",
                    created=int(time.time()),
                    model=request.model,
                    choices=[
                        ai_pb2.Choice(
                            index=0,
                            message=ai_pb2.Message(
                                role="assistant",
                                content=response.content[0].text
                            ),
                            finish_reason="stop"
                        )
                    ],
                    usage=ai_pb2.Usage(
                        prompt_tokens=response.usage.input_tokens,
                        completion_tokens=response.usage.output_tokens,
                        total_tokens=response.usage.input_tokens + response.usage.output_tokens
                    )
                )
            else:
                response = client.chat.completions.create(
                    model=request.model,
                    messages=messages,
                    **params
                )

                return ai_pb2.ChatResponse(
                    id=response.id,
                    object=response.object,
                    created=response.created,
                    model=response.model,
                    choices=[
                        ai_pb2.Choice(
                            index=choice.index,
                            message=ai_pb2.Message(
                                role=choice.message.role,
                                content=choice.message.content
                            ),
                            finish_reason=choice.finish_reason
                        )
                        for choice in response.choices
                    ],
                    usage=ai_pb2.Usage(
                        prompt_tokens=response.usage.prompt_tokens,
                        completion_tokens=response.usage.completion_tokens,
                        total_tokens=response.usage.total_tokens
                    )
                )

        except Exception as e:
            logger.error(f"Chat error: {e}")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return ai_pb2.ChatResponse()

    def ChatStream(self, request, context):
        """Handle streaming chat completion request."""
        try:
            logger.info(f"ChatStream request - model: {request.model}")

            client = self._get_client(
                request.provider,
                request.api_key,
                request.base_url if request.base_url else None
            )

            messages = self._convert_messages(request.messages)
            params = dict(request.parameters) if request.parameters else {}
            params['stream'] = True

            if request.provider == "anthropic":
                with client.messages.stream(
                    model=request.model,
                    messages=messages,
                    **params
                ) as stream:
                    for text in stream.text_stream:
                        yield ai_pb2.ChatStreamResponse(
                            id=f"stream-{int(time.time())}",
                            object="chat.chunk",
                            created=int(time.time()),
                            model=request.model,
                            delta=ai_pb2.Choice(
                                index=0,
                                message=ai_pb2.Message(
                                    role="assistant",
                                    content=text
                                )
                            ),
                            done=False
                        )
                yield ai_pb2.ChatStreamResponse(
                    id=f"stream-{int(time.time())}",
                    object="chat.chunk",
                    created=int(time.time()),
                    model=request.model,
                    done=True
                )
            else:
                response = client.chat.completions.create(
                    model=request.model,
                    messages=messages,
                    **params
                )

                for chunk in response:
                    delta_content = ""
                    if chunk.choices and len(chunk.choices) > 0:
                        choice = chunk.choices[0]
                        if choice.delta and choice.delta.content:
                            delta_content = choice.delta.content
                    yield ai_pb2.ChatStreamResponse(
                        id=chunk.id,
                        object=chunk.object,
                        created=chunk.created,
                        model=chunk.model,
                        delta=ai_pb2.Choice(
                            index=0,
                            message=ai_pb2.Message(
                                role="assistant",
                                content=delta_content
                            )
                        ),
                        done=False
                    )

                yield ai_pb2.ChatStreamResponse(
                    id="done",
                    object="chat.chunk",
                    created=int(time.time()),
                    model=request.model,
                    done=True
                )

        except Exception as e:
            logger.error(f"ChatStream error: {e}")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))


def serve(port=50051, max_workers=10):
    """Start the gRPC server."""
    if ai_pb2_grpc is None:
        logger.error("Proto modules not generated. Run: python -m grpc_tools.protoc -I../../proto --python_out=. --grpc_python_out=. ../../proto/ai.proto")
        return

    server = grpc.server(futures.ThreadPoolExecutor(max_workers=max_workers))
    ai_pb2_grpc.add_AIServiceServicer_to_server(AIServiceServicer(), server)
    server.add_insecure_port(f'[::]:{port}')
    server.start()
    logger.info(f"AI Service started on port {port}")

    try:
        while True:
            time.sleep(86400)
    except KeyboardInterrupt:
        server.stop(0)


if __name__ == '__main__':
    port = int(os.getenv('GRPC_PORT', '50051'))
    serve(port=port)
