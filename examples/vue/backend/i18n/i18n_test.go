package i18n

import "testing"

func TestTranslateLocales(t *testing.T) {
	cases := []struct {
		locale string
		source string
		want   string
	}{
		{"en-US", "Repay Shareholder Loan", "Repay Shareholder Loan"},
		{"zh-CN", "Repay Shareholder Loan", "偿还股东借款"},
		{"ja-JP", "Repay Shareholder Loan", "株主ローンを返済する"},
		{"ko-KR", "Repay Shareholder Loan", "주주 대출 상환"},
		{"fr-FR", "Repay Shareholder Loan", "Remboursement du prêt aux actionnaires"},
		{"it-IT", "Repay Shareholder Loan", "Rimborso del prestito agli azionisti"},
		{"fr-FR", "Welcome, {name}", "Bienvenue, {name}"},
		{"zh-CN,zh;q=0.9", "Repay Shareholder Loan", "偿还股东借款"},
		{"es-ES", "Repay Shareholder Loan", "Repay Shareholder Loan"},
	}
	for _, tc := range cases {
		if got := Translate(tc.locale, tc.source); got != tc.want {
			t.Errorf("Translate(%q, %q) = %q, want %q", tc.locale, tc.source, got, tc.want)
		}
	}
	if got := Translate("zh-CN", M(M_EN_repay_shareholder_loan__DrFj)); got != "偿还股东借款" {
		t.Errorf("generated key translation = %q", got)
	}
}
