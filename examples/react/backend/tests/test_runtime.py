"""Tests for the Python runtime + generated message constants."""
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from app.i18n import messages  # noqa: E402
from app.i18n.runtime import normalize, translate  # noqa: E402


class RuntimeTest(unittest.TestCase):
    def test_translations_and_fallback(self):
        self.assertEqual(translate("en-US", messages.m_EN_repay_shareholder_loan__DrFj), "Repay Shareholder Loan")
        self.assertEqual(translate("zh-CN", messages.m_EN_repay_shareholder_loan__DrFj), "偿还股东借款")
        self.assertEqual(translate("ja-JP", messages.m_EN_welcome_name__JF34), "ようこそ、{name}")
        self.assertEqual(translate("fr-FR", messages.m_EN_repay_shareholder_loan__DrFj), "Remboursement du prêt aux actionnaires")
        self.assertEqual(translate("it-IT", messages.m_EN_repay_shareholder_loan__DrFj), "Rimborso del prestito agli azionisti")
        self.assertEqual(translate("es-ES", messages.m_EN_repay_shareholder_loan__DrFj), "Repay Shareholder Loan")
        self.assertEqual(translate("fr-CA", messages.m_EN_repay_shareholder_loan__DrFj), "Remboursement du prêt aux actionnaires")
        self.assertEqual(translate("zh-CN,zh;q=0.9", messages.m_EN_repay_shareholder_loan__DrFj), "偿还股东借款")
        self.assertEqual(normalize(None), "en-US")


if __name__ == "__main__":
    unittest.main()
