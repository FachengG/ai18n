// Example React usage of the generated module in ./i18n/messages.ts.
// Importing locale JSON directly works with Vite/TypeScript resolveJsonModule,
// or fetch the same files from the Python backend instead.
import {
  I18nProvider,
  useI18n,
  m_EN_repay_shareholder_loan__DrFj,
  m_EN_welcome_name__JF34,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import frFR from "../../backend/i18n/locales/fr-FR.json";
import itIT from "../../backend/i18n/locales/it-IT.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = {
  "en-US": enUS,
  "fr-FR": frFR,
  "it-IT": itIT,
  "ja-JP": jaJP,
  "ko-KR": koKR,
  "zh-CN": zhCN,
};

function LoanNotice() {
  const { t } = useI18n();
  return <h1>{t(m_EN_repay_shareholder_loan__DrFj)}</h1>;
}

function Greeting({ name }: { name: string }) {
  const { t } = useI18n();
  return <p>{t(m_EN_welcome_name__JF34, { name })}</p>;
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={catalogs}>
      <LoanNotice />
      <Greeting name="Ada" />
    </I18nProvider>
  );
}
