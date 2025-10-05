import logging

import numpy as np
from fastapi import APIRouter, status, HTTPException

from .models import Request, Post
from .service import EmbeddingsService

logger = logging.getLogger()
embeddings_router = APIRouter(
    prefix="/embeddings",
)

title_weight = 0.55
body_weight = 0.45


@embeddings_router.post("")
async def embedd(request: Request, prompt_name: str):
    try:
        embedding = EmbeddingsService.embedd(request.text, prompt_name)
    except ValueError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail={"message": str(e)})
    except RuntimeError as e:
        logger.error(e)
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail={"message": str(e)})

    return {"embedding": embedding}


@embeddings_router.post("/post")
async def embedd_post(post: Post):
    try:
        embedding_title = EmbeddingsService.embedd(post.title, "search_document")
        embedding_body = EmbeddingsService.embedd(post.body, "search_document")

        embedding = (title_weight * np.array(embedding_title) + body_weight * np.array(embedding_body)) / (
                title_weight + body_weight)
        embedding = embedding.tolist()
    except ValueError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail={"message": str(e)})
    except RuntimeError as e:
        logger.error(e)
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail={"message": str(e)})

    return {"embedding": embedding}
