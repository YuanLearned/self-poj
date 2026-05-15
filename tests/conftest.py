"""Shared fixtures for all tests."""

import pytest
import requests
import time
import os

BACKEND_URL = os.getenv("BACKEND_URL", "http://localhost:18080")
FRONTEND_URL = os.getenv("FRONTEND_URL", "http://localhost:5173")


class APIClient:
    """Lightweight REST client for backend API testing."""

    def __init__(self, base_url: str = BACKEND_URL):
        self.base_url = base_url.rstrip("/")
        self.session = requests.Session()
        self.session.headers["Content-Type"] = "application/json"
        self.created_ids: dict[str, list[str]] = {}

    def _url(self, path: str) -> str:
        return f"{self.base_url}{path}"

    def get(self, path: str, **kwargs):
        return self.session.get(self._url(path), **kwargs)

    def post(self, path: str, **kwargs):
        return self.session.post(self._url(path), **kwargs)

    def put(self, path: str, **kwargs):
        return self.session.put(self._url(path), **kwargs)

    def delete(self, path: str, **kwargs):
        return self.session.delete(self._url(path), **kwargs)

    def track_id(self, resource: str, id_val: str):
        self.created_ids.setdefault(resource, []).append(id_val)

    def cleanup(self):
        """Delete tracked resources in reverse order."""
        for resource, ids in self.created_ids.items():
            for id_val in reversed(ids):
                try:
                    self.delete(f"/api/v1/{resource}/{id_val}")
                except Exception:
                    pass


@pytest.fixture(scope="session")
def api():
    """Session-scoped API client."""
    client = APIClient()
    yield client
    client.cleanup()


@pytest.fixture(scope="session")
def base_url():
    return BACKEND_URL


@pytest.fixture(scope="session")
def frontend_url():
    return FRONTEND_URL


@pytest.fixture(scope="session")
def wait_for_services():
    """Ensure backend is reachable before running tests."""
    for _ in range(30):
        try:
            r = requests.get(f"{BACKEND_URL}/health", timeout=2)
            if r.status_code == 200:
                return True
        except Exception:
            pass
        time.sleep(1)
    pytest.fail(f"Backend at {BACKEND_URL} is not reachable")
