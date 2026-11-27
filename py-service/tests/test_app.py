import httpx
import pytest
from fastapi.testclient import TestClient

from app.main import app, discount_for, get_client


def fake_go(request: httpx.Request) -> httpx.Response:
    if request.url.path == "/analyze":
        return httpx.Response(200, json={
            "customer": "c1", "total": 6000.0, "item_count": 3, "average_line": 3000.0,
            "top": [{"name": "a", "total": 4000.0}, {"name": "b", "total": 2000.0}],
        })
    if request.url.path == "/products" and request.method == "GET":
        return httpx.Response(200, json=[])
    return httpx.Response(422, json={"error": "bad"})


@pytest.fixture()
def client():
    mock = httpx.AsyncClient(transport=httpx.MockTransport(fake_go), base_url="http://go")
    app.dependency_overrides[get_client] = lambda: mock
    yield TestClient(app)
    app.dependency_overrides.clear()


def test_ping(client):
    assert client.get("/ping").json() == {"message": "pong"}


def test_order_applies_discount(client):
    body = {"customer": "c1", "lines": [{"name": "a", "price": 2000, "qty": 2}, {"name": "b", "price": 2000, "qty": 1}]}
    r = client.post("/orders", json=body)
    assert r.status_code == 200
    data = r.json()
    assert data["discount"] == 300.0 and data["to_pay"] == 5700.0


def test_order_validation(client):
    assert client.post("/orders", json={"customer": "c", "lines": []}).status_code == 422


def test_downstream_error_is_forwarded(client):
    assert client.post("/products", json={}).status_code == 422


@pytest.mark.parametrize("total,expected", [(100, 0), (5000, 250), (20000, 2000)])
def test_discount(total, expected):
    assert discount_for(total) == expected
