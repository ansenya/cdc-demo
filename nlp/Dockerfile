FROM python:3.12-slim-bullseye AS model_loader

RUN pip install --no-cache-dir huggingface_hub hf_xet

RUN python3 -c "\
from huggingface_hub import snapshot_download; \
snapshot_download(repo_id='deepvk/USER2-base', \
local_dir='./embedder', \
allow_patterns=[\
'model.safetensors', 'config.json', 'tokenizer.json', \
'tokenizer_config.json', 'special_tokens_map.json', \
'modules.json', 'config_sentence_transformers.json', '1_Pooling/'\
])\
"

FROM python:3.12-slim

WORKDIR /app

COPY --from=model_loader /embedder ./embedder

RUN apt-get update && apt-get install -y --no-install-recommends curl wget \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

RUN pip install --no-cache-dir torch==2.8.0 --index-url https://download.pytorch.org/whl/cpu

COPY requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

COPY . .

CMD ["python3", "-m", "src.run"]