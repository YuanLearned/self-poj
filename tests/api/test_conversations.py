"""Conversation + Chat API tests."""

import pytest


@pytest.mark.api
class TestConversationAPI:

    @pytest.fixture(autouse=True)
    def setup_model_and_apikey(self, api):
        """Create API key and model needed for conversations."""
        r = api.post("/api/v1/apikeys", json={
            "name": "TestKey", "provider": "deepseek", "api_key": "sk-test"
        })
        self.api_key_id = r.json()["data"]["id"]

        r = api.post("/api/v1/models", json={
            "name": "deepseek-chat",
            "display_name": "DS Chat",
            "provider": "deepseek",
            "model_type": "chat",
            "api_key_id": self.api_key_id,
        })
        self.model_id = r.json()["data"]["id"]

    def test_create_conversation(self, api):
        r = api.post("/api/v1/conversations", json={
            "title": "Test Chat",
            "user_id": "test-user",
            "model_id": self.model_id,
        })
        assert r.status_code == 201
        data = r.json()
        assert data["data"]["title"] == "Test Chat"
        assert data["data"]["status"] == "active"
        api.track_id("conversations", data["data"]["id"])

    def test_list_conversations(self, api):
        api.post("/api/v1/conversations", json={
            "title": "ListMe", "user_id": "user-1",
        })
        r = api.get("/api/v1/conversations?user_id=user-1")
        assert r.status_code == 200
        assert "items" in r.json()["data"]

    def test_get_conversation(self, api):
        r = api.post("/api/v1/conversations", json={
            "title": "GetMe", "user_id": "user-1",
        })
        cid = r.json()["data"]["id"]
        api.track_id("conversations", cid)

        r = api.get(f"/api/v1/conversations/{cid}")
        assert r.status_code == 200
        assert r.json()["data"]["title"] == "GetMe"

    def test_update_conversation(self, api):
        r = api.post("/api/v1/conversations", json={
            "title": "Old", "user_id": "user-1",
        })
        cid = r.json()["data"]["id"]
        api.track_id("conversations", cid)

        r = api.put(f"/api/v1/conversations/{cid}", json={"title": "NewTitle"})
        assert r.status_code == 200
        assert r.json()["data"]["title"] == "NewTitle"

    def test_delete_conversation(self, api):
        r = api.post("/api/v1/conversations", json={
            "title": "DelMe", "user_id": "user-1",
        })
        cid = r.json()["data"]["id"]

        r = api.delete(f"/api/v1/conversations/{cid}")
        assert r.status_code == 200

        r = api.get(f"/api/v1/conversations/{cid}")
        assert r.status_code != 200  # soft deleted

    def test_chat_requires_model(self, api):
        """Chat should fail if conversation has no model."""
        r = api.post("/api/v1/conversations", json={
            "title": "NoModel", "user_id": "user-1",
        })
        cid = r.json()["data"]["id"]
        api.track_id("conversations", cid)

        r = api.post(f"/api/v1/conversations/{cid}/chat", json={
            "content": "Hello",
        })
        # Should fail because no model_id set (model/API key missing)
        assert r.status_code != 200

    def test_get_messages_empty(self, api):
        r = api.post("/api/v1/conversations", json={
            "title": "Empty", "user_id": "user-1",
        })
        cid = r.json()["data"]["id"]
        api.track_id("conversations", cid)

        r = api.get(f"/api/v1/conversations/{cid}/messages")
        assert r.status_code == 200
        assert r.json()["data"] == [] or r.json()["data"]["items"] == []


@pytest.mark.smoke
class TestSmoke:
    """Quick health checks."""

    def test_health(self, api):
        r = api.get("/health")
        assert r.status_code == 200
        assert r.json()["data"]["status"] == "healthy"

    def test_hello(self, api):
        r = api.get("/api/v1/hello")
        assert r.status_code == 200

    def test_codes(self, api):
        r = api.get("/api/v1/codes")
        assert r.status_code == 200

    def test_dashboard(self, api):
        r = api.get("/api/v1/dashboard/stats")
        assert r.status_code == 200
