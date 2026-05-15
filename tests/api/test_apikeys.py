"""API Key CRUD API tests."""

import pytest


@pytest.mark.api
class TestAPIKeyAPI:

    def test_create_apikey(self, api):
        r = api.post("/api/v1/apikeys", json={
            "name": "My DeepSeek Key",
            "provider": "deepseek",
            "api_key": "sk-test-key-12345",
            "base_url": "https://api.deepseek.com",
            "enabled": True,
        })
        assert r.status_code == 201
        data = r.json()
        assert data["data"]["provider"] == "deepseek"
        assert data["data"]["enabled"] is True
        # Sensitive field should NOT be returned in response
        assert "api_key" not in data["data"]
        api.track_id("apikeys", data["data"]["id"])

    def test_list_apikeys(self, api):
        r = api.get("/api/v1/apikeys")
        assert r.status_code == 200
        assert "items" in r.json()["data"]

    def test_get_apikey(self, api):
        r = api.post("/api/v1/apikeys", json={
            "name": "GetKey", "provider": "openai", "api_key": "sk-test",
        })
        kid = r.json()["data"]["id"]
        api.track_id("apikeys", kid)

        r = api.get(f"/api/v1/apikeys/{kid}")
        assert r.status_code == 200

    def test_update_apikey(self, api):
        r = api.post("/api/v1/apikeys", json={
            "name": "OldKey", "provider": "anthropic", "api_key": "sk-old",
        })
        kid = r.json()["data"]["id"]
        api.track_id("apikeys", kid)

        r = api.put(f"/api/v1/apikeys/{kid}", json={
            "name": "NewKey", "enabled": False,
        })
        assert r.status_code == 200
        assert r.json()["data"]["name"] == "NewKey"

    def test_delete_apikey(self, api):
        r = api.post("/api/v1/apikeys", json={
            "name": "DelKey", "provider": "deepseek", "api_key": "sk-del",
        })
        kid = r.json()["data"]["id"]

        r = api.delete(f"/api/v1/apikeys/{kid}")
        assert r.status_code == 200

        r = api.get(f"/api/v1/apikeys/{kid}")
        assert r.status_code != 200  # soft deleted
