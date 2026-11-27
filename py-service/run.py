"""Запуск через uvicorn; SIGINT/SIGTERM → корректная остановка (lifespan)."""
import os

import uvicorn

if __name__ == "__main__":
    uvicorn.run("app.main:app", host="0.0.0.0", port=int(os.getenv("PORT", "8092")),
                timeout_graceful_shutdown=5)
