"""Model CRUD API tests."""

import pytest


@pytest.mark.api
class TestModelAPI:

    def test_create_model(self, api):
        r = api.post("/api/v1/models", json={
            "name": "deepseek-chat",
            "display_name": "DeepSeek Chat",
            "provider": "deepseek",
            "model_type": "chat",
            "price_input": 0.14,
            "price_output": 0.28,
        })
        assert r.status_code == 201
        data = r.json()
        assert data["data"]["name"] == "deepseek-chat"
        assert data["data"]["model_type"] == "chat"
        api.track_id("models", data["data"]["id"])

    def test_list_models(self, api):
        r = api.get("/api/v1/models")
        assert r.status_code == 200
        assert "items" in r.json()["data"]

    def test_get_model(self, api):
        r = api.post("/api/v1/models", json={
            "name": "gpt-4o",
            "display_name": "GPT-4o",
            "provider": "openai",
            "model_type": "chat",
        })
        mid = r.json()["data"]["id"]
        api.track_id("models", mid)

        r = api.get(f"/api/v1/models/{mid}")
        assert r.status_code == 200

    def test_update_model(self, api):
        r = api.post("/api/v1/models", json={
            "name": "old-model",
            "display_name": "Old",
            "provider": "openai",
            "model_type": "chat",
        })
        mid = r.json()["data"]["id"]
        api.track_id("models", mid)

        r = api.put(f"/api/v1/models/{mid}", json={
            "display_name": "NewDisplay",
            "price_input": 0.5,
            "price_output": 1.0,
        })
        assert r.status_code == 200
        assert r.json()["data"]["display_name"] == "NewDisplay"

    def test_delete_model(self, api):
        r = api.post("/api/v1/models", json={
            "name": "del-model",
            "display_name": "Del",
            "provider": "deepseek",
            "model_type": "chat",
        })
        mid = r.json()["data"]["id"]

        r = api.delete(f"/api/v1/models/{mid}")
        assert r.status_code == 200

        r = api.get(f"/api/v1/models/{mid}")
        assert r.status_code != 200  # soft deleted

    def test_list_by_provider(self, api):
        r = api.get("/api/v1/models?provider=deepseek")
        assert r.status_code == 200
