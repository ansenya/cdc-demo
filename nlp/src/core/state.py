import logging

import torch
from sentence_transformers import SentenceTransformer, CrossEncoder

logger = logging.getLogger()


class AppState:
    def __init__(self):
        self.embedder: SentenceTransformer | None = None

    def load_embedder(self):
        if self.embedder is None:
            logger.info('Loading embedder')
            device = self.__get_device()
            try:
                self.embedder = SentenceTransformer("/app/embedder", device=device)
            except FileNotFoundError:
                logger.warning('No embedder file. Loading from the Internet.')
                self.embedder = SentenceTransformer("deepvk/USER2-base", device=device)
            logger.info('Embedder loaded')
        return self.embedder

    @staticmethod
    def __get_device():
        if torch.cuda.is_available():
            return 'cuda'
        elif torch.mps.is_available():
            return 'mps'
        else:
            return 'cpu'


state = AppState()
