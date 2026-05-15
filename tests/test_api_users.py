"""User CRUD API tests."""

import pytest


@pytest.mark.api
class TestUserAPI:
    """User management endpoint tests."""

    def test_create_user(self, api):
        r = api.post("/api/v1/users", json={
            "name": "Test User",
            "email": "test@example.com",
            "password": "secret123",
            "age": 25,
        })
        assert r.status_code == 201
        data = r.json()
        assert data["data"]["name"] == "Test User"
        assert data["data"]["email"] == "test@example.com"
        api.track_id("users", data["data"]["id"])

    @pytest.mark.skip(reason="Partial unique index may not be enforced in SQLite via Ent/Atlas")
    def test_create_user_duplicate_email(self, api):
        r1 = api.post("/api/v1/users", json={
            "name": "Dup", "email": "dup@example.com", "password": "pwd"
        })
        assert r1.status_code == 201
        r2 = api.post("/api/v1/users", json={
            "name": "Dup2", "email": r1.json()["data"]["email"], "password": "pwd"
        })
        assert r2.status_code != 201

    def test_list_users(self, api):
        r = api.get("/api/v1/users")
        assert r.status_code == 200
        data = r.json()
        assert "items" in data["data"]
        assert "total" in data["data"]

    def test_get_user(self, api):
        # create first
        r = api.post("/api/v1/users", json={
            "name": "GetMe", "email": "getme@example.com", "password": "pwd"
        })
        uid = r.json()["data"]["id"]
        api.track_id("users", uid)

        r = api.get(f"/api/v1/users/{uid}")
        assert r.status_code == 200
        assert r.json()["data"]["id"] == uid

    def test_get_user_not_found(self, api):
        r = api.get("/api/v1/users/nonexistent-id")
        assert r.status_code != 200

    def test_update_user(self, api):
        r = api.post("/api/v1/users", json={
            "name": "Old", "email": "update@example.com", "password": "pwd"
        })
        uid = r.json()["data"]["id"]
        api.track_id("users", uid)

        r = api.put(f"/api/v1/users/{uid}", json={"name": "NewName", "age": 30})
        assert r.status_code == 201
        assert r.json()["data"]["name"] == "NewName"

    def test_delete_user(self, api):
        r = api.post("/api/v1/users", json={
            "name": "DelMe", "email": "delme@example.com", "password": "pwd"
        })
        uid = r.json()["data"]["id"]

        r = api.delete(f"/api/v1/users/{uid}")
        assert r.status_code == 200

        # soft-deleted, should not appear in list
        r = api.get(f"/api/v1/users/{uid}")
        assert r.status_code != 200  # not found after soft delete

    def test_validation_missing_fields(self, api):
        r = api.post("/api/v1/users", json={"name": "NoEmail"})
        assert r.status_code == 400
