"""FastAPI-шлюз: принимает заказы, считает итоги через Go-сервис (Gin)."""
import logging
import os
import time
from contextlib import asynccontextmanager

import httpx
from fastapi import Depends, FastAPI, HTTPException, Request
from pydantic import BaseModel, Field

GO_URL = os.getenv("GO_SERVICE_URL", "http://localhost:8091")
logger = logging.getLogger("gateway")
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")


class Line(BaseModel):
    name: str = Field(min_length=1, description="Название позиции")
    price: float = Field(ge=0)
    qty: int = Field(gt=0)


class OrderIn(BaseModel):
    customer: str = Field(min_length=1)
    lines: list[Line] = Field(min_length=1)


class LineTotal(BaseModel):
    name: str
    total: float


class OrderOut(BaseModel):
    customer: str
    total: float
    item_count: int
    average_line: float
    top: list[LineTotal]
    discount: float
    to_pay: float


@asynccontextmanager
async def lifespan(app: FastAPI):
    # graceful shutdown: клиент закрывается при остановке сервера (SIGTERM/SIGINT)
    app.state.client = httpx.AsyncClient(base_url=GO_URL, timeout=5.0)
    logger.info("старт, Go-сервис: %s", GO_URL)
    yield
    await app.state.client.aclose()
    logger.info("остановлен")


app = FastAPI(title="Каталог товаров — шлюз (FastAPI)", version="1.0.0", lifespan=lifespan)


def get_client(request: Request) -> httpx.AsyncClient:
    return request.app.state.client


@app.middleware("http")
async def log_requests(request: Request, call_next):
    start = time.perf_counter()
    response = await call_next(request)
    logger.info("%s %s -> %d (%.1f ms)", request.method, request.url.path,
                response.status_code, (time.perf_counter() - start) * 1000)
    return response


@app.get("/ping", tags=["service"])
async def ping() -> dict[str, str]:
    return {"message": "pong"}


@app.get("/products", tags=["catalog"])
async def list_items(client: httpx.AsyncClient = Depends(get_client)) -> list[dict]:
    """Список записей из Go-сервиса."""
    return await _call(client, "GET", "/products")


@app.post("/products", status_code=201, tags=["catalog"])
async def create_item(item: dict, client: httpx.AsyncClient = Depends(get_client)) -> dict:
    """Создать запись (валидирует Go-сервис)."""
    return await _call(client, "POST", "/products", json=item)


@app.post("/orders", response_model=OrderOut, tags=["orders"])
async def make_order(order: OrderIn, client: httpx.AsyncClient = Depends(get_client)) -> OrderOut:
    """Сложная вложенная структура → Go считает итоги → Python применяет скидку."""
    data = await _call(client, "POST", "/analyze", json=order.model_dump())
    discount = discount_for(data["total"])
    return OrderOut(**data, discount=discount, to_pay=round(data["total"] - discount, 2))


def discount_for(total: float) -> float:
    """5% от 5000, 10% от 20000."""
    if total >= 20_000:
        return round(total * 0.10, 2)
    if total >= 5_000:
        return round(total * 0.05, 2)
    return 0.0


async def _call(client: httpx.AsyncClient, method: str, path: str, **kwargs):
    try:
        resp = await client.request(method, path, **kwargs)
    except httpx.HTTPError as exc:
        raise HTTPException(502, f"Go-сервис недоступен: {exc}") from exc
    if resp.status_code >= 400:
        raise HTTPException(resp.status_code, resp.json())
    return resp.json()
