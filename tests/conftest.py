"""Root fixtures shared across all test layers."""

import pytest
import requests
import time
import os

BACKEND_URL = os.getenv("BACKEND_URL", "http://localhost:18080")
FRONTEND_URL = os.getenv("FRONTEND_URL", "http://localhost:5173")
GRPC_ADDR = os.getenv("GRPC_ADDR", "localhost:50051")


@pytest.fixture(scope="session")
def backend_url():
    return BACKEND_URL


@pytest.fixture(scope="session")
def frontend_url():
    return FRONTEND_URL


@pytest.fixture(scope="session")
def grpc_addr():
    return GRPC_ADDR


@pytest.fixture(scope="session", autouse=True)
def wait_for_backend():
    """Ensure backend is reachable before any tests run."""
    for _ in range(30):
        try:
            r = requests.get(f"{BACKEND_URL}/health", timeout=2)
            if r.status_code == 200:
                return
        except Exception:
            pass
        time.sleep(1)
    pytest.fail(f"Backend at {BACKEND_URL} is not reachable")
