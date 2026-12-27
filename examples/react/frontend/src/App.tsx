import { useEffect, useRef, useState } from "react";
import {
  I18nProvider,
  useI18n,
  EN_a5Tj_machine_coin_25,
  EN_Rry4_machine_coin_50,
  EN_jFnP_machine_coin_100,
  EN_hD3P_machine_coin_500,
  EN_DrFj_landing_title,
  EN_JF34_landing_subtitle,
  EN_JehP_landing_feature_signin,
  EN_eH3P_landing_feature_operate,
  EN_r7nj_landing_feature_i18n,
  EN_PFnj_landing_cta,
  EN_4en4_landing_footer,
  EN_H57P_landing_percentnote,
  EN_5yjP_landing_tip,
  EN_rjjj_common_language,
  EN_3ehj_language_enus,
  EN_r5H4_language_zhcn,
  EN_trnP_language_eses,
  EN_e4RP_language_jajp,
  EN_t5yj_common_back,
  EN_7F4P_login_title,
  EN_5D7P_login_subtitle,
  EN_JRej_login_username,
  EN_frRj_login_usernameplaceholder,
  EN_PFh4_login_password,
  EN_PeeP_login_passwordplaceholder,
  EN_fH7P_login_submit,
  EN_j74j_login_submitting,
  EN_eFFj_login_demohint,
  EN_Dej4_login_usernamerequired,
  EN_y5TP_login_passwordrequired,
  EN_Heaj_login_networkerror,
  EN_F5P4_machine_title,
  EN_TrjP_machine_greeting,
  EN_f4jP_machine_balance,
  EN_T37j_machine_inserttitle,
  EN_FRhj_machine_productstitle,
  EN_Jr4j_machine_productcode,
  EN_aFe4_machine_productstock,
  EN_aeyP_machine_productoutofstock,
  EN_7H3P_machine_productbuy,
  EN_D75j_machine_restock,
  EN_RFRj_machine_refund,
  EN_Hef4_machine_logout,
  EN_45rP_machine_logstitle,
  EN_jyjP_machine_logsempty,
  EN_Dj4j_machine_logshint,
  EN_herj_machine_loading,
  EN_e5R4_machine_inserting,
  EN_frfP_machine_dispensing,
  EN_74RP_machine_refunding,
  EN_n3aj_machine_restocking,
  EN_P4jP_error_requestfailed,
  EN_f7tj_action_loggedout,
  EN_J7Rj_log_level_info,
  EN_tFfj_log_level_warn,
  EN_4eH4_log_level_error,
} from "./i18n/messages";

export type Catalogs = Record<string, Record<string, string>>;
export type Locale = "en-US" | "zh-CN" | "es-ES" | "ja-JP";
export const LOCALES: Locale[] = ["en-US", "zh-CN", "es-ES", "ja-JP"];

interface Product {
  id: string;
  code: string;
  name: string;
  price_cents: number;
  stock: number;
}
interface LogEntry {
  level: "info" | "warn" | "error";
  message: string;
  time: string;
}
interface MachineState {
  locale: string;
  balance_cents: number;
  coin_count: number;
  products: Product[];
  logs: LogEntry[];
  message?: string;
}
interface Status {
  kind: "ok" | "error";
  text: string;
}

const LOCALE_LABELS: Record<Locale, string> = {
  "en-US": EN_3ehj_language_enus,
  "zh-CN": EN_r5H4_language_zhcn,
  "es-ES": EN_trnP_language_eses,
  "ja-JP": EN_e4RP_language_jajp,
};
const COINS: Array<{ cents: number; key: string }> = [
  { cents: 25, key: EN_a5Tj_machine_coin_25 },
  { cents: 50, key: EN_Rry4_machine_coin_50 },
  { cents: 100, key: EN_jFnP_machine_coin_100 },
  { cents: 500, key: EN_hD3P_machine_coin_500 },
];
const LOG_LEVEL_LABELS: Record<LogEntry["level"], string> = {
  info: EN_J7Rj_log_level_info,
  warn: EN_tFfj_log_level_warn,
  error: EN_4eH4_log_level_error,
};
const DEMO = { username: "demo", password: "vending123" };

function money(cents: number, locale: string): string {
  return new Intl.NumberFormat(locale, { style: "currency", currency: "USD" }).format(cents / 100);
}
function timeText(iso: string, locale: string): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime())
    ? iso
    : new Intl.DateTimeFormat(locale, { dateStyle: "short", timeStyle: "medium" }).format(date);
}

async function apiCall<T>(
  path: string,
  locale: string,
  token: string,
  method = "GET",
  body?: unknown,
): Promise<{ data?: T; error?: string; network?: boolean }> {
  try {
    const response = await fetch(path, {
      method,
      headers: {
        "Accept-Language": locale,
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const payload = (await response.json().catch(() => ({}))) as Record<string, unknown>;
    if (!response.ok) return { error: typeof payload.error === "string" ? payload.error : undefined };
    return { data: payload as T };
  } catch {
    return { network: true };
  }
}

function LanguageBar({ locale, setLocale }: { locale: Locale; setLocale: (next: Locale) => void }) {
  const { t } = useI18n();
  return (
    <nav className="lang" aria-label={t(EN_rjjj_common_language)}>
      <span>{t(EN_rjjj_common_language)}:</span>
      {LOCALES.map((code) => (
        <button
          key={code}
          type="button"
          aria-pressed={code === locale}
          disabled={code === locale}
          onClick={() => setLocale(code)}
        >
          {t(LOCALE_LABELS[code])}
        </button>
      ))}
    </nav>
  );
}

function VendingApp({ locale, setLocale }: { locale: Locale; setLocale: (next: Locale) => void }) {
  const { t } = useI18n();
  const [view, setView] = useState<"landing" | "login" | "machine">("landing");
  const [token, setToken] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<Status | null>(null);
  const [machine, setMachine] = useState<MachineState | null>(null);
  const loadedFor = useRef("");

  useEffect(() => {
    document.documentElement.lang = locale;
    document.title = t(EN_DrFj_landing_title);
  }, [locale, t]);

  useEffect(() => {
    if (!token || view !== "machine") return;
    const key = `${token}:${locale}`;
    if (loadedFor.current === key) return;
    loadedFor.current = key;
    void apiCall<MachineState>("/api/machine", locale, token).then((result) => {
      if (result.data) setMachine(result.data);
      else if (!result.network) {
        setToken("");
        setView("login");
        setStatus({ kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) });
      } else {
        setStatus({ kind: "error", text: t(EN_P4jP_error_requestfailed) });
      }
    });
  }, [locale, token, view, t]);

  function switchLocale(next: Locale) {
    setLocale(next);
    loadedFor.current = "";
    setStatus(null);
  }

  async function signIn(event: React.FormEvent) {
    event.preventDefault();
    const name = username.trim();
    if (!name) {
      setStatus({ kind: "error", text: t(EN_Dej4_login_usernamerequired) });
      return;
    }
    if (!password.trim()) {
      setStatus({ kind: "error", text: t(EN_y5TP_login_passwordrequired) });
      return;
    }
    setBusy(true);
    setStatus(null);
    const result = await apiCall<{ token: string; user: { username: string }; message: string }>(
      "/api/login",
      locale,
      "",
      "POST",
      { username: name, password },
    );
    setBusy(false);
    if (result.network) {
      setStatus({ kind: "error", text: t(EN_Heaj_login_networkerror) });
      return;
    }
    if (!result.data) {
      setStatus({ kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) });
      return;
    }
    setToken(result.data.token);
    setUsername(result.data.user.username);
    setPassword("");
    setMachine(null);
    loadedFor.current = "";
    setStatus({ kind: "ok", text: result.data.message });
    setView("machine");
  }

  async function action(path: string, body?: unknown, pendingKey?: string) {
    if (!token) return;
    setBusy(true);
    if (pendingKey) setStatus({ kind: "ok", text: t(pendingKey) });
    const result = await apiCall<MachineState>(path, locale, token, "POST", body);
    setBusy(false);
    if (result.network) {
      setStatus({ kind: "error", text: t(EN_P4jP_error_requestfailed) });
      return;
    }
    if (!result.data) {
      setStatus({ kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) });
      // Refresh localized logs so a warning generated by the failed action appears.
      const refreshed = await apiCall<MachineState>("/api/machine", locale, token);
      if (refreshed.data) setMachine(refreshed.data);
      return;
    }
    setMachine(result.data);
    setStatus({ kind: "ok", text: result.data.message ?? "" });
  }

  async function signOut() {
    let message = "";
    if (token) {
      const result = await apiCall<{ message: string }>("/api/logout", locale, token, "POST");
      if (result.data?.message) message = result.data.message;
    }
    setToken("");
    setMachine(null);
    setUsername("");
    setPassword("");
    loadedFor.current = "";
    setStatus({ kind: "ok", text: message || t(EN_f7tj_action_loggedout) });
    setView("landing");
  }

  return (
    <main>
      <header>
        <LanguageBar locale={locale} setLocale={switchLocale} />
      </header>
      {status && (
        <p role={status.kind === "error" ? "alert" : "status"} className={`status ${status.kind}`}>
          {status.text}
        </p>
      )}

      {view === "landing" && (
        <section aria-labelledby="landing-title">
          <h1 id="landing-title">{t(EN_DrFj_landing_title)}</h1>
          <p>{t(EN_JF34_landing_subtitle)}</p>
          <ul>
            <li>{t(EN_JehP_landing_feature_signin)}</li>
            <li>{t(EN_eH3P_landing_feature_operate)}</li>
            <li>{t(EN_r7nj_landing_feature_i18n)}</li>
          </ul>
          <p>{t(EN_H57P_landing_percentnote)}</p>
          <p>{t(EN_5yjP_landing_tip)}</p>
          <button type="button" onClick={() => { setStatus(null); setView("login"); }}>
            {t(EN_PFnj_landing_cta)}
          </button>
          <footer>{t(EN_4en4_landing_footer)}</footer>
        </section>
      )}

      {view === "login" && (
        <section aria-labelledby="login-title">
          <h1 id="login-title">{t(EN_7F4P_login_title)}</h1>
          <p>{t(EN_5D7P_login_subtitle)}</p>
          <form onSubmit={signIn} noValidate>
            <label htmlFor="username">{t(EN_JRej_login_username)}</label>
            <input
              id="username"
              name="username"
              autoComplete="username"
              placeholder={t(EN_frRj_login_usernameplaceholder)}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
            />
            <label htmlFor="password">{t(EN_PFh4_login_password)}</label>
            <input
              id="password"
              name="password"
              type="password"
              autoComplete="current-password"
              placeholder={t(EN_PeeP_login_passwordplaceholder)}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
            <button type="submit" disabled={busy} aria-busy={busy}>
              {busy ? t(EN_j74j_login_submitting) : t(EN_fH7P_login_submit)}
            </button>
          </form>
          <p>{t(EN_eFFj_login_demohint, { username: DEMO.username, password: DEMO.password })}</p>
          <button type="button" onClick={() => { setStatus(null); setView("landing"); }}>
            {t(EN_t5yj_common_back)}
          </button>
        </section>
      )}

      {view === "machine" && (
        <section aria-labelledby="machine-title">
          <h1 id="machine-title">{t(EN_F5P4_machine_title)}</h1>
          <p>{t(EN_TrjP_machine_greeting, { name: username })}</p>
          {!machine ? (
            <p aria-busy="true">{t(EN_herj_machine_loading)}</p>
          ) : (
            <>
              <p>
                {t(EN_f4jP_machine_balance, {
                  balance: money(machine.balance_cents, locale),
                  coin_count: machine.coin_count,
                })}
              </p>
              <button type="button" onClick={signOut}>{t(EN_Hef4_machine_logout)}</button>

              <h2>{t(EN_T37j_machine_inserttitle)}</h2>
              <div role="group" aria-label={t(EN_T37j_machine_inserttitle)}>
                {COINS.map((coin) => (
                  <button
                    key={coin.cents}
                    type="button"
                    disabled={busy}
                    onClick={() => action("/api/coins", { amount_cents: coin.cents }, EN_e5R4_machine_inserting)}
                  >
                    {t(coin.key)}
                  </button>
                ))}
              </div>

              <h2>{t(EN_FRhj_machine_productstitle)}</h2>
              <ul className="products">
                {machine.products.map((product) => (
                  <li key={product.id}>
                    <strong>{product.name}</strong>{" "}
                    <span>({t(EN_Jr4j_machine_productcode, { code: product.code })})</span>{" "}
                    <span>{money(product.price_cents, locale)}</span>{" "}
                    <span>
                      {product.stock > 0
                        ? t(EN_aFe4_machine_productstock, { count: product.stock })
                        : t(EN_aeyP_machine_productoutofstock)}
                    </span>{" "}
                    <button
                      type="button"
                      disabled={busy || product.stock <= 0}
                      onClick={() => action("/api/purchase", { product_id: product.id }, EN_frfP_machine_dispensing)}
                    >
                      {t(EN_7H3P_machine_productbuy, { product: product.name })}
                    </button>
                  </li>
                ))}
              </ul>

              <div role="group" aria-label={t(EN_FRhj_machine_productstitle)}>
                <button type="button" disabled={busy} onClick={() => action("/api/restock", undefined, EN_n3aj_machine_restocking)}>
                  {t(EN_D75j_machine_restock)}
                </button>
                <button type="button" disabled={busy} onClick={() => action("/api/refund", undefined, EN_74RP_machine_refunding)}>
                  {t(EN_RFRj_machine_refund)}
                </button>
              </div>

              <h2>{t(EN_45rP_machine_logstitle)}</h2>
              <p>{t(EN_Dj4j_machine_logshint)}</p>
              {machine.logs.length === 0 ? (
                <p>{t(EN_jyjP_machine_logsempty)}</p>
              ) : (
                <ol className="logs">
                  {machine.logs.map((entry, index) => (
                    <li key={`${entry.time}-${index}`} className={`log ${entry.level}`}>
                      <span>{t(LOG_LEVEL_LABELS[entry.level])}</span>{" "}
                      <time dateTime={entry.time}>{timeText(entry.time, locale)}</time>{" "}
                      <span>{entry.message}</span>
                    </li>
                  ))}
                </ol>
              )}
            </>
          )}
        </section>
      )}
    </main>
  );
}

export function App({ catalogs }: { catalogs: Catalogs }) {
  const [locale, setLocale] = useState<Locale>("en-US");
  return (
    <I18nProvider locale={locale} catalogs={catalogs}>
      <VendingApp locale={locale} setLocale={setLocale} />
    </I18nProvider>
  );
}
