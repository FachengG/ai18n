"""Django view example using generated Python message constants."""
from django.http import JsonResponse
from django.utils.translation import get_language

from app.i18n import messages
from app.i18n.runtime import translate


def summary(request):
    locale = request.headers.get("Accept-Language") or get_language()
    return JsonResponse({"message": translate(locale, messages.m_EN_repay_shareholder_loan__DrFj)})
