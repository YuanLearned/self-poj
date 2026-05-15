"""Product CRUD API tests."""

import pytest


@pytest.mark.api
class TestProductAPI:

    def test_create_product(self, api):
        r = api.post("/api/v1/products", json={
            "name": "iPhone 15",
            "description": "Latest iPhone",
            "price": 6999.00,
            "stock": 100,
        })
        assert r.status_code == 201
        data = r.json()
        assert data["data"]["name"] == "iPhone 15"
        assert float(data["data"]["price"]) == 6999.00
        api.track_id("products", data["data"]["id"])

    def test_list_products(self, api):
        r = api.get("/api/v1/products")
        assert r.status_code == 200
        assert "items" in r.json()["data"]

    def test_get_product(self, api):
        r = api.post("/api/v1/products", json={
            "name": "MacBook", "price": 9999, "stock": 50
        })
        pid = r.json()["data"]["id"]
        api.track_id("products", pid)

        r = api.get(f"/api/v1/products/{pid}")
        assert r.status_code == 200
        assert r.json()["data"]["name"] == "MacBook"

    def test_update_product(self, api):
        r = api.post("/api/v1/products", json={
            "name": "Old", "price": 100, "stock": 10
        })
        pid = r.json()["data"]["id"]
        api.track_id("products", pid)

        r = api.put(f"/api/v1/products/{pid}", json={"name": "New", "price": 200})
        assert r.status_code == 201
        assert r.json()["data"]["name"] == "New"

    def test_delete_product(self, api):
        r = api.post("/api/v1/products", json={
            "name": "DeleteMe", "price": 1, "stock": 1
        })
        pid = r.json()["data"]["id"]

        r = api.delete(f"/api/v1/products/{pid}")
        assert r.status_code == 200

        r = api.get(f"/api/v1/products/{pid}")
        assert r.status_code != 200  # soft deleted

    def test_validation_negative_price(self, api):
        r = api.post("/api/v1/products", json={
            "name": "Bad", "price": -10, "stock": 1
        })
        assert r.status_code != 201
