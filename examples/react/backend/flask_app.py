"""Flask backend example using generated Python message constants."""
from flask import Flask, jsonify, request

from app.i18n import messages
from app.i18n.runtime import translate

app = Flask(__name__)


@app.get("/summary")
def summary():
    locale = request.accept_languages.best_match(["en-US", "fr-FR", "it-IT", "ja-JP", "ko-KR", "zh-CN"])
    return jsonify(message=translate(locale, messages.m_EN_repay_shareholder_loan__DrFj))
