from fastapi import APIRouter
from .embeddings.routes import embeddings_router

api_router = APIRouter(
    tags=["api"],
)
api_router.include_router(embeddings_router)
