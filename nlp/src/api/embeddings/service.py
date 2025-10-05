from src.core.state import state

model = state.load_embedder()


class EmbeddingsService:
    @staticmethod
    def embedd(text: str, prompt_name: str) -> list[float]:
        try:
            embedded_text = model.encode(text, prompt_name=prompt_name, normalize_embeddings=True)
        except Exception as e:
            raise RuntimeError(f"Failed to encode post: {e}")

        return embedded_text.tolist()
