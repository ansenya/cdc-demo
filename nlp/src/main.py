import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI
from src.api import api_router
from src.core.state import state


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("NLP service started", extra={"event": "startup"})
    state.load_embedder()
    yield
    logger.info("NLP service stopped", extra={"event": "shutdown"})


logger = logging.getLogger()

app = FastAPI(
    title="NLP app",
    lifespan=lifespan
)
app.include_router(api_router)


@app.get('/ping')
def ping():
    return "pong"

