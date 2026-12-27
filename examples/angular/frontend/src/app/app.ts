// Mini Vending Angular UI using the generated I18nService and message constants.
import { Component, OnInit, inject, signal } from "@angular/core";
import {
  I18nService,
  type LocaleCatalogs,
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
} from "../i18n/messages";

type Locale = "en-US" | "zh-CN" | "es-ES" | "ja-JP";
interface Product { id: string; code: string; name: string; price_cents: number; stock: number }
interface LogEntry { level: "info" | "warn" | "error"; message: string; time: string }
interface MachineState { locale: string; balance_cents: number; coin_count: number; products: Product[]; logs: LogEntry[]; message?: string }
interface ApiResult<T> { data?: T; error?: string; network?: boolean }
interface Status { kind: "ok" | "error"; text: string }

@Component({
  selector: "app-root",
  standalone: true,
  template: `
    <main>
      <header>
        <nav class="lang" [attr.aria-label]="t(labels.commonLanguage)">
          <span>{{ t(labels.commonLanguage) }}:</span>
          @for (code of locales; track code) {
            <button
              type="button"
              [attr.aria-pressed]="locale() === code"
              [disabled]="locale() === code"
              (click)="switchLocale(code)"
            >
              {{ t(localeKey(code)) }}
            </button>
          }
        </nav>
      </header>

      @if (status(); as current) {
        <p [attr.role]="current.kind === 'error' ? 'alert' : 'status'" [class]="'status ' + current.kind">
          {{ current.text }}
        </p>
      }

      @if (view() === "landing") {
        <section aria-labelledby="landing-title">
          <h1 id="landing-title">{{ t(labels.landingTitle) }}</h1>
          <p>{{ t(labels.landingSubtitle) }}</p>
          <ul>
            <li>{{ t(labels.landingFeatureSignin) }}</li>
            <li>{{ t(labels.landingFeatureOperate) }}</li>
            <li>{{ t(labels.landingFeatureI18n) }}</li>
          </ul>
          <p>{{ t(labels.landingPercentNote) }}</p>
          <p>{{ t(labels.landingTip) }}</p>
          <button type="button" (click)="goLogin()">{{ t(labels.landingCta) }}</button>
          <footer>{{ t(labels.landingFooter) }}</footer>
        </section>
      } @else if (view() === "login") {
        <section aria-labelledby="login-title">
          <h1 id="login-title">{{ t(labels.loginTitle) }}</h1>
          <p>{{ t(labels.loginSubtitle) }}</p>
          <form (submit)="signIn($event)" novalidate>
            <label for="username">{{ t(labels.loginUsername) }}</label>
            <input
              id="username"
              name="username"
              autocomplete="username"
              [placeholder]="t(labels.loginUsernamePlaceholder)"
              [value]="username()"
              (input)="username.set(inputValue($event))"
            />
            <label for="password">{{ t(labels.loginPassword) }}</label>
            <input
              id="password"
              name="password"
              type="password"
              autocomplete="current-password"
              [placeholder]="t(labels.loginPasswordPlaceholder)"
              [value]="password()"
              (input)="password.set(inputValue($event))"
            />
            <button type="submit" [disabled]="busy()" [attr.aria-busy]="busy()">
              {{ busy() ? t(labels.loginSubmitting) : t(labels.loginSubmit) }}
            </button>
          </form>
          <p>{{ t(labels.loginDemoHint, { username: demoUsername, password: demoPassword }) }}</p>
          <button type="button" (click)="goLanding()">{{ t(labels.commonBack) }}</button>
        </section>
      } @else {
        <section aria-labelledby="machine-title">
          <h1 id="machine-title">{{ t(labels.machineTitle) }}</h1>
          <p>{{ t(labels.machineGreeting, { name: username() }) }}</p>
          @if (!machine()) {
            <p aria-busy="true">{{ t(labels.machineLoading) }}</p>
          } @else if (machine(); as state) {
            <p>{{ t(labels.machineBalance, { balance: money(state.balance_cents), coin_count: state.coin_count }) }}</p>
            <button type="button" (click)="signOut()">{{ t(labels.machineLogout) }}</button>

            <h2>{{ t(labels.machineInsertTitle) }}</h2>
            <div role="group" [attr.aria-label]="t(labels.machineInsertTitle)">
              @for (coin of coins; track coin.cents) {
                <button type="button" [disabled]="busy()" (click)="insertCoin(coin.cents)">
                  {{ t(coin.key) }}
                </button>
              }
            </div>

            <h2>{{ t(labels.machineProductsTitle) }}</h2>
            <ul class="products">
              @for (product of state.products; track product.id) {
                <li>
                  <strong>{{ product.name }}</strong>
                  <span>({{ t(labels.machineProductCode, { code: product.code }) }})</span>
                  <span>{{ money(product.price_cents) }}</span>
                  <span>
                    {{ product.stock > 0 ? t(labels.machineProductStock, { count: product.stock }) : t(labels.machineProductOutOfStock) }}
                  </span>
                  <button type="button" [disabled]="busy() || product.stock <= 0" (click)="purchase(product)">
                    {{ t(labels.machineProductBuy, { product: product.name }) }}
                  </button>
                </li>
              }
            </ul>

            <div role="group" [attr.aria-label]="t(labels.machineProductsTitle)">
              <button type="button" [disabled]="busy()" (click)="restock()">{{ t(labels.machineRestock) }}</button>
              <button type="button" [disabled]="busy()" (click)="refund()">{{ t(labels.machineRefund) }}</button>
            </div>

            <h2>{{ t(labels.machineLogsTitle) }}</h2>
            <p>{{ t(labels.machineLogsHint) }}</p>
            @if (state.logs.length === 0) {
              <p>{{ t(labels.machineLogsEmpty) }}</p>
            } @else {
              <ol class="logs">
                @for (entry of state.logs; track $index) {
                  <li [class]="'log ' + entry.level">
                    <span>{{ t(logLevelKey(entry.level)) }}</span>
                    <time [attr.datetime]="entry.time">{{ timeText(entry.time) }}</time>
                    <span>{{ entry.message }}</span>
                  </li>
                }
              </ol>
            }
          }
        </section>
      }
    </main>
  `,
})
export class App implements OnInit {
  private readonly i18n = inject(I18nService);
  readonly locales: Locale[] = ["en-US", "zh-CN", "es-ES", "ja-JP"];
  readonly labels = {
    commonLanguage: EN_rjjj_common_language,
    commonBack: EN_t5yj_common_back,
    landingTitle: EN_DrFj_landing_title,
    landingSubtitle: EN_JF34_landing_subtitle,
    landingFeatureSignin: EN_JehP_landing_feature_signin,
    landingFeatureOperate: EN_eH3P_landing_feature_operate,
    landingFeatureI18n: EN_r7nj_landing_feature_i18n,
    landingPercentNote: EN_H57P_landing_percentnote,
    landingTip: EN_5yjP_landing_tip,
    landingCta: EN_PFnj_landing_cta,
    landingFooter: EN_4en4_landing_footer,
    loginTitle: EN_7F4P_login_title,
    loginSubtitle: EN_5D7P_login_subtitle,
    loginUsername: EN_JRej_login_username,
    loginUsernamePlaceholder: EN_frRj_login_usernameplaceholder,
    loginPassword: EN_PFh4_login_password,
    loginPasswordPlaceholder: EN_PeeP_login_passwordplaceholder,
    loginSubmit: EN_fH7P_login_submit,
    loginSubmitting: EN_j74j_login_submitting,
    loginDemoHint: EN_eFFj_login_demohint,
    loginUsernameRequired: EN_Dej4_login_usernamerequired,
    loginPasswordRequired: EN_y5TP_login_passwordrequired,
    loginNetworkError: EN_Heaj_login_networkerror,
    machineTitle: EN_F5P4_machine_title,
    machineGreeting: EN_TrjP_machine_greeting,
    machineBalance: EN_f4jP_machine_balance,
    machineInsertTitle: EN_T37j_machine_inserttitle,
    machineProductsTitle: EN_FRhj_machine_productstitle,
    machineProductCode: EN_Jr4j_machine_productcode,
    machineProductStock: EN_aFe4_machine_productstock,
    machineProductOutOfStock: EN_aeyP_machine_productoutofstock,
    machineProductBuy: EN_7H3P_machine_productbuy,
    machineRestock: EN_D75j_machine_restock,
    machineRefund: EN_RFRj_machine_refund,
    machineLogout: EN_Hef4_machine_logout,
    machineLogsTitle: EN_45rP_machine_logstitle,
    machineLogsEmpty: EN_jyjP_machine_logsempty,
    machineLogsHint: EN_Dj4j_machine_logshint,
    machineLoading: EN_herj_machine_loading,
    machineInserting: EN_e5R4_machine_inserting,
    machineDispensing: EN_frfP_machine_dispensing,
    machineRefunding: EN_74RP_machine_refunding,
    machineRestocking: EN_n3aj_machine_restocking,
    errorRequestFailed: EN_P4jP_error_requestfailed,
    actionLoggedOut: EN_f7tj_action_loggedout,
  } as const;
  private readonly localeLabels: Record<Locale, string> = {
    "en-US": EN_3ehj_language_enus,
    "zh-CN": EN_r5H4_language_zhcn,
    "es-ES": EN_trnP_language_eses,
    "ja-JP": EN_e4RP_language_jajp,
  };
  private readonly logLevelLabels: Record<LogEntry["level"], string> = {
    info: EN_J7Rj_log_level_info,
    warn: EN_tFfj_log_level_warn,
    error: EN_4eH4_log_level_error,
  };
  readonly coins = [
    { cents: 25, key: EN_a5Tj_machine_coin_25 },
    { cents: 50, key: EN_Rry4_machine_coin_50 },
    { cents: 100, key: EN_jFnP_machine_coin_100 },
    { cents: 500, key: EN_hD3P_machine_coin_500 },
  ];
  readonly demoUsername = "demo";
  readonly demoPassword = "vending123";
  readonly locale = signal<Locale>("en-US");
  readonly view = signal<"landing" | "login" | "machine">("landing");
  readonly busy = signal(false);
  readonly status = signal<Status | null>(null);
  readonly machine = signal<MachineState | null>(null);
  readonly username = signal("");
  readonly password = signal("");
  private readonly token = signal("");
  private catalogs: LocaleCatalogs = {};
  private loadedFor = "";

  ngOnInit(): void {
    void this.loadCatalogs();
  }

  private async loadCatalogs(): Promise<void> {
    try {
      const response = await fetch("/api/i18n", { headers: { "Accept-Language": this.locale() } });
      if (!response.ok) throw new Error("catalog request failed");
      const payload = (await response.json()) as { source_locale: string; locales: LocaleCatalogs };
      this.catalogs = payload.locales;
      this.configureLocale();
    } catch {
      // ai18n-ignore
      this.status.set({ kind: "error", text: "Could not load translations. Start the backend and reload." });
    }
  }

  private configureLocale(): void {
    this.i18n.configure(this.locale(), this.catalogs, "en-US");
    document.documentElement.lang = this.locale();
    document.title = this.t(this.labels.landingTitle);
  }

  t(key: string, params?: Record<string, string | number>): string {
    this.locale();
    return this.i18n.t(key, params);
  }

  localeKey(code: Locale): string {
    return this.localeLabels[code];
  }

  logLevelKey(level: LogEntry["level"]): string {
    return this.logLevelLabels[level];
  }

  inputValue(event: Event): string {
    return (event.target as HTMLInputElement).value;
  }

  money(cents: number): string {
    return new Intl.NumberFormat(this.locale(), { style: "currency", currency: "USD" }).format(cents / 100);
  }

  timeText(iso: string): string {
    const date = new Date(iso);
    return Number.isNaN(date.getTime())
      ? iso
      : new Intl.DateTimeFormat(this.locale(), { dateStyle: "short", timeStyle: "medium" }).format(date);
  }

  switchLocale(next: Locale): void {
    this.locale.set(next);
    this.configureLocale();
    this.loadedFor = "";
    this.status.set(null);
    if (this.view() === "machine") void this.loadMachine();
  }

  goLogin(): void {
    this.status.set(null);
    this.view.set("login");
  }

  goLanding(): void {
    this.status.set(null);
    this.view.set("landing");
  }

  private async call<T>(path: string, method = "GET", body?: unknown): Promise<ApiResult<T>> {
    try {
      const response = await fetch(path, {
        method,
        headers: {
          "Accept-Language": this.locale(),
          "Content-Type": "application/json",
          ...(this.token() ? { Authorization: "Bearer " + this.token() } : {}),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
      const payload = (await response.json().catch(() => ({}))) as Record<string, unknown>;
      if (!response.ok) return { error: typeof payload["error"] === "string" ? payload["error"] : undefined };
      return { data: payload as T };
    } catch {
      return { network: true };
    }
  }

  private async loadMachine(): Promise<void> {
    if (!this.token()) return;
    const key = this.token() + ":" + this.locale();
    if (this.loadedFor === key) return;
    this.loadedFor = key;
    const result = await this.call<MachineState>("/api/machine");
    if (result.data) {
      this.machine.set(result.data);
    } else if (result.network) {
      this.status.set({ kind: "error", text: this.t(this.labels.errorRequestFailed) });
    } else {
      this.token.set("");
      this.view.set("login");
      this.status.set({ kind: "error", text: result.error ?? this.t(this.labels.errorRequestFailed) });
    }
  }

  async signIn(event: Event): Promise<void> {
    event.preventDefault();
    const name = this.username().trim();
    if (!name) {
      this.status.set({ kind: "error", text: this.t(this.labels.loginUsernameRequired) });
      return;
    }
    if (!this.password().trim()) {
      this.status.set({ kind: "error", text: this.t(this.labels.loginPasswordRequired) });
      return;
    }
    this.busy.set(true);
    this.status.set(null);
    const result = await this.call<{ token: string; user: { username: string }; message: string }>(
      "/api/login",
      "POST",
      { username: name, password: this.password() },
    );
    this.busy.set(false);
    if (result.network) {
      this.status.set({ kind: "error", text: this.t(this.labels.loginNetworkError) });
      return;
    }
    if (!result.data) {
      this.status.set({ kind: "error", text: result.error ?? this.t(this.labels.errorRequestFailed) });
      return;
    }
    this.token.set(result.data.token);
    this.username.set(result.data.user.username);
    this.password.set("");
    this.machine.set(null);
    this.loadedFor = "";
    this.status.set({ kind: "ok", text: result.data.message });
    this.view.set("machine");
    await this.loadMachine();
  }

  private async action(path: string, body?: unknown, pendingKey?: string): Promise<void> {
    if (!this.token()) return;
    this.busy.set(true);
    if (pendingKey) this.status.set({ kind: "ok", text: this.t(pendingKey) });
    const result = await this.call<MachineState>(path, "POST", body);
    this.busy.set(false);
    if (result.network) {
      this.status.set({ kind: "error", text: this.t(this.labels.errorRequestFailed) });
      return;
    }
    if (!result.data) {
      this.status.set({ kind: "error", text: result.error ?? this.t(this.labels.errorRequestFailed) });
      const refreshed = await this.call<MachineState>("/api/machine");
      if (refreshed.data) this.machine.set(refreshed.data);
      return;
    }
    this.machine.set(result.data);
    this.status.set({ kind: "ok", text: result.data.message ?? "" });
  }

  insertCoin(cents: number): void {
    void this.action("/api/coins", { amount_cents: cents }, this.labels.machineInserting);
  }

  purchase(product: Product): void {
    void this.action("/api/purchase", { product_id: product.id }, this.labels.machineDispensing);
  }

  restock(): void {
    void this.action("/api/restock", undefined, this.labels.machineRestocking);
  }

  refund(): void {
    void this.action("/api/refund", undefined, this.labels.machineRefunding);
  }

  async signOut(): Promise<void> {
    let message = "";
    if (this.token()) {
      const result = await this.call<{ message: string }>("/api/logout", "POST");
      if (result.data?.message) message = result.data.message;
    }
    this.token.set("");
    this.machine.set(null);
    this.username.set("");
    this.password.set("");
    this.loadedFor = "";
    this.status.set({ kind: "ok", text: message || this.t(this.labels.actionLoggedOut) });
    this.view.set("landing");
  }
}
