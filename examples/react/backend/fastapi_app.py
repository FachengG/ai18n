"""FastAPI backend example using generated Python message constants."""
from fastapi import FastAPI, Header

from app.i18n import messages
from app.i18n.runtime import translate

app = FastAPI()


@app.get("/summary")
def summary(accept_language: str | None = Header(default=None)):
    return {"message": translate(accept_language, messages.m_EN_repay_shareholder_loan__DrFj)}
