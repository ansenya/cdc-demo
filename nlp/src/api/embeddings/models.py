from pydantic import BaseModel


class Request(BaseModel):
    text: str = ''

class Post(BaseModel):
    title: str = ''
    body: str = ''
