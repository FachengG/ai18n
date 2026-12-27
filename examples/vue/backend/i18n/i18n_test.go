package i18n

import "testing"

func TestTranslateLocalesAndKeys(t *testing.T) {
	cases := []struct {
		locale, want string
		key          MessageKey
		params       map[string]string
	}{
		{"en-US", "Mini Vending", EN_DrFj_landing_title, nil},
		{"zh-CN", "迷你自动贩卖机", EN_DrFj_landing_title, nil},
		{"es-ES", "Mini expendedora", EN_DrFj_landing_title, nil},
		{"ja-JP", "ミニ自販機", EN_DrFj_landing_title, nil},
		{"fr-FR", "Mini Vending", EN_DrFj_landing_title, nil},
		{"zh-CN,zh;q=0.9", "迷你自动贩卖机", EN_DrFj_landing_title, nil},
		{"es-ES", "¡Bienvenido, Ada!", EN_jjnj_login_success, map[string]string{"name": "Ada"}},
		{"en-US", "100% in-memory, 0% database.", EN_H57P_landing_percentnote, nil},
		{"zh-CN", "提示：“先投币，再选择商品。”", EN_5yjP_landing_tip, nil},
		{"ja-JP", "デモアカウント：demo / vending123", EN_eFFj_login_demohint, map[string]string{"username": "demo", "password": "vending123"}},
	}
	for _, tc := range cases {
		if got := TranslateMessage(tc.locale, tc.key, tc.params); got != tc.want {
			t.Errorf("TranslateMessage(%q, %s) = %q, want %q", tc.locale, tc.key.tag, got, tc.want)
		}
	}
	if got := Translate("zh-CN", M(EN_DrFj_landing_title)); got != "迷你自动贩卖机" {
		t.Errorf("generated variable translation = %q", got)
	}
	if normalize := Normalize("ja_JP"); normalize != "ja-JP" {
		t.Errorf("Normalize(ja_JP) = %q", normalize)
	}
	if len(Catalogs()["zh-CN"]) != len(Catalogs()["en-US"]) {
		t.Error("locale tag sets differ")
	}
}

func TestGeneratedMessageKeyMapCoversCatalog(t *testing.T) {
	if len(MessageKeys) == 0 {
		t.Fatal("generated MessageKeys map is empty")
	}
	for key, generated := range MessageKeys {
		if i18nTag := M(generated); i18nTag == "" {
			t.Errorf("MessageKeys[%q] has empty tag", key)
		}
	}
}
