// Example Angular component using the generated I18nService and tag constants.
import { Component } from "@angular/core";
import {
  I18nService,
  m_EN_repay_shareholder_loan__DrFj,
  m_EN_welcome_name__JF34,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import frFR from "../../backend/i18n/locales/fr-FR.json";
import itIT from "../../backend/i18n/locales/it-IT.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

@Component({
  selector: "app-root",
  standalone: true,
  template: `
    <h1>{{ i18n.t(MsgRepayShareholderLoan) }}</h1>
    <p>{{ i18n.t(MsgWelcomeName, { name: "Ada" }) }}</p>
  `,
})
export class AppComponent {
  readonly MsgRepayShareholderLoan = m_EN_repay_shareholder_loan__DrFj;
  readonly MsgWelcomeName = m_EN_welcome_name__JF34;

  constructor(readonly i18n: I18nService) {
    i18n.configure(
      "zh-CN",
      { "en-US": enUS, "fr-FR": frFR, "it-IT": itIT, "ja-JP": jaJP, "ko-KR": koKR, "zh-CN": zhCN },
      "en-US",
    );
  }
}
