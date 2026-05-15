"""API test fixtures - REST client for backend testing."""

import os
import pytest
import requests

BACKEND_URL = os.getenv("BACKEND_URL", "http://localhost:18080")


class APIClient:
    """Lightweight REST client with auto-cleanup."""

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
        for resource, ids in self.created_ids.items():
            for id_val in reversed(ids):
                try:
                    self.delete(f"/api/v1/{resource}/{id_val}")
                except Exception:
                    pass


@pytest.fixture(scope="session")
def api():
    client = APIClient()
    yield client
    client.cleanup()
