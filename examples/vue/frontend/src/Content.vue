<!-- Mini Vending UI using the generated Vue runtime and semantic message keys. -->
<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import {
  useReactiveI18n,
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

type Locale = "en-US" | "zh-CN" | "es-ES" | "ja-JP";
interface Product { id: string; code: string; name: string; price_cents: number; stock: number }
interface LogEntry { level: "info" | "warn" | "error"; message: string; time: string }
interface MachineState { locale: string; balance_cents: number; coin_count: number; products: Product[]; logs: LogEntry[]; message?: string }
interface Status { kind: "ok" | "error"; text: string }

const LOCALES: Locale[] = ["en-US", "zh-CN", "es-ES", "ja-JP"];
const LOCALE_LABELS: Record<Locale, string> = {
  "en-US": EN_3ehj_language_enus,
  "zh-CN": EN_r5H4_language_zhcn,
  "es-ES": EN_trnP_language_eses,
  "ja-JP": EN_e4RP_language_jajp,
};
const COINS = [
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

const i18n = useReactiveI18n();
const t = i18n.t;
const locale = i18n.locale;
const view = ref<"landing" | "login" | "machine">("landing");
const token = ref("");
const username = ref("");
const password = ref("");
const busy = ref(false);
const status = ref<Status | null>(null);
const machine = ref<MachineState | null>(null);
let loadedFor = "";

function money(cents: number): string {
  return new Intl.NumberFormat(locale.value, { style: "currency", currency: "USD" }).format(cents / 100);
}
function timeText(iso: string): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime())
    ? iso
    : new Intl.DateTimeFormat(locale.value, { dateStyle: "short", timeStyle: "medium" }).format(date);
}

async function apiCall<T>(path: string, method = "GET", body?: unknown): Promise<{ data?: T; error?: string; network?: boolean }> {
  try {
    const response = await fetch(path, {
      method,
      headers: {
        "Accept-Language": locale.value,
        "Content-Type": "application/json",
        ...(token.value ? { Authorization: `Bearer ${token.value}` } : {}),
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

async function loadMachine() {
  if (!token.value) return;
  const key = `${token.value}:${locale.value}`;
  if (loadedFor === key) return;
  loadedFor = key;
  const result = await apiCall<MachineState>("/api/machine");
  if (result.data) {
    machine.value = result.data;
  } else if (result.network) {
    status.value = { kind: "error", text: t(EN_P4jP_error_requestfailed) };
  } else {
    token.value = "";
    view.value = "login";
    status.value = { kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) };
  }
}

function switchLocale(next: Locale) {
  i18n.setLocale(next);
  loadedFor = "";
  status.value = null;
}

watch([locale, token, view], () => {
  if (view.value === "machine") void loadMachine();
});

onMounted(() => {
  document.documentElement.lang = locale.value;
});

watch(locale, (next) => {
  document.documentElement.lang = next;
  document.title = t(EN_DrFj_landing_title);
}, { immediate: true });

async function signIn() {
  const name = username.value.trim();
  if (!name) {
    status.value = { kind: "error", text: t(EN_Dej4_login_usernamerequired) };
    return;
  }
  if (!password.value.trim()) {
    status.value = { kind: "error", text: t(EN_y5TP_login_passwordrequired) };
    return;
  }
  busy.value = true;
  status.value = null;
  const result = await apiCall<{ token: string; user: { username: string }; message: string }>("/api/login", "POST", {
    username: name,
    password: password.value,
  });
  busy.value = false;
  if (result.network) {
    status.value = { kind: "error", text: t(EN_Heaj_login_networkerror) };
    return;
  }
  if (!result.data) {
    status.value = { kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) };
    return;
  }
  token.value = result.data.token;
  username.value = result.data.user.username;
  password.value = "";
  machine.value = null;
  loadedFor = "";
  status.value = { kind: "ok", text: result.data.message };
  view.value = "machine";
}

async function action(path: string, body?: unknown, pendingKey?: string) {
  if (!token.value) return;
  busy.value = true;
  if (pendingKey) status.value = { kind: "ok", text: t(pendingKey) };
  const result = await apiCall<MachineState>(path, "POST", body);
  busy.value = false;
  if (result.network) {
    status.value = { kind: "error", text: t(EN_P4jP_error_requestfailed) };
    return;
  }
  if (!result.data) {
    status.value = { kind: "error", text: result.error ?? t(EN_P4jP_error_requestfailed) };
    const refreshed = await apiCall<MachineState>("/api/machine");
    if (refreshed.data) machine.value = refreshed.data;
    return;
  }
  machine.value = result.data;
  status.value = { kind: "ok", text: result.data.message ?? "" };
}

async function signOut() {
  let message = "";
  if (token.value) {
    const result = await apiCall<{ message: string }>("/api/logout", "POST");
    if (result.data?.message) message = result.data.message;
  }
  token.value = "";
  machine.value = null;
  username.value = "";
  password.value = "";
  loadedFor = "";
  status.value = { kind: "ok", text: message || t(EN_f7tj_action_loggedout) };
  view.value = "landing";
}
</script>

<template>
  <main>
    <header>
      <nav class="lang" :aria-label="t(EN_rjjj_common_language)">
        <span>{{ t(EN_rjjj_common_language) }}:</span>
        <button
          v-for="code in LOCALES"
          :key="code"
          type="button"
          :aria-pressed="locale === code"
          :disabled="locale === code"
          @click="switchLocale(code as Locale)"
        >
          {{ t(LOCALE_LABELS[code]) }}
        </button>
      </nav>
    </header>

    <p v-if="status" :role="status.kind === 'error' ? 'alert' : 'status'" :class="['status', status.kind]">
      {{ status.text }}
    </p>

    <section v-if="view === 'landing'" aria-labelledby="landing-title">
      <h1 id="landing-title">{{ t(EN_DrFj_landing_title) }}</h1>
      <p>{{ t(EN_JF34_landing_subtitle) }}</p>
      <ul>
        <li>{{ t(EN_JehP_landing_feature_signin) }}</li>
        <li>{{ t(EN_eH3P_landing_feature_operate) }}</li>
        <li>{{ t(EN_r7nj_landing_feature_i18n) }}</li>
      </ul>
      <p>{{ t(EN_H57P_landing_percentnote) }}</p>
      <p>{{ t(EN_5yjP_landing_tip) }}</p>
      <button type="button" @click="status = null; view = 'login'">{{ t(EN_PFnj_landing_cta) }}</button>
      <footer>{{ t(EN_4en4_landing_footer) }}</footer>
    </section>

    <section v-else-if="view === 'login'" aria-labelledby="login-title">
      <h1 id="login-title">{{ t(EN_7F4P_login_title) }}</h1>
      <p>{{ t(EN_5D7P_login_subtitle) }}</p>
      <form @submit.prevent="signIn" novalidate>
        <label for="username">{{ t(EN_JRej_login_username) }}</label>
        <input
          id="username"
          v-model="username"
          name="username"
          autocomplete="username"
          :placeholder="t(EN_frRj_login_usernameplaceholder)"
        />
        <label for="password">{{ t(EN_PFh4_login_password) }}</label>
        <input
          id="password"
          v-model="password"
          name="password"
          type="password"
          autocomplete="current-password"
          :placeholder="t(EN_PeeP_login_passwordplaceholder)"
        />
        <button type="submit" :disabled="busy" :aria-busy="busy">
          {{ busy ? t(EN_j74j_login_submitting) : t(EN_fH7P_login_submit) }}
        </button>
      </form>
      <p>{{ t(EN_eFFj_login_demohint, { username: DEMO.username, password: DEMO.password }) }}</p>
      <button type="button" @click="status = null; view = 'landing'">{{ t(EN_t5yj_common_back) }}</button>
    </section>

    <section v-else aria-labelledby="machine-title">
      <h1 id="machine-title">{{ t(EN_F5P4_machine_title) }}</h1>
      <p>{{ t(EN_TrjP_machine_greeting, { name: username }) }}</p>
      <p v-if="!machine" aria-busy="true">{{ t(EN_herj_machine_loading) }}</p>
      <template v-else>
        <p>
          {{ t(EN_f4jP_machine_balance, { balance: money(machine.balance_cents), coin_count: machine.coin_count }) }}
        </p>
        <button type="button" @click="signOut">{{ t(EN_Hef4_machine_logout) }}</button>

        <h2>{{ t(EN_T37j_machine_inserttitle) }}</h2>
        <div role="group" :aria-label="t(EN_T37j_machine_inserttitle)">
          <button
            v-for="coin in COINS"
            :key="coin.cents"
            type="button"
            :disabled="busy"
            @click="action('/api/coins', { amount_cents: coin.cents }, EN_e5R4_machine_inserting)"
          >
            {{ t(coin.key) }}
          </button>
        </div>

        <h2>{{ t(EN_FRhj_machine_productstitle) }}</h2>
        <ul class="products">
          <li v-for="product in machine.products" :key="product.id">
            <strong>{{ product.name }}</strong>
            <span>({{ t(EN_Jr4j_machine_productcode, { code: product.code }) }})</span>
            <span>{{ money(product.price_cents) }}</span>
            <span>
              {{ product.stock > 0 ? t(EN_aFe4_machine_productstock, { count: product.stock }) : t(EN_aeyP_machine_productoutofstock) }}
            </span>
            <button
              type="button"
              :disabled="busy || product.stock <= 0"
              @click="action('/api/purchase', { product_id: product.id }, EN_frfP_machine_dispensing)"
            >
              {{ t(EN_7H3P_machine_productbuy, { product: product.name }) }}
            </button>
          </li>
        </ul>

        <div role="group" :aria-label="t(EN_FRhj_machine_productstitle)">
          <button type="button" :disabled="busy" @click="action('/api/restock', undefined, EN_n3aj_machine_restocking)">
            {{ t(EN_D75j_machine_restock) }}
          </button>
          <button type="button" :disabled="busy" @click="action('/api/refund', undefined, EN_74RP_machine_refunding)">
            {{ t(EN_RFRj_machine_refund) }}
          </button>
        </div>

        <h2>{{ t(EN_45rP_machine_logstitle) }}</h2>
        <p>{{ t(EN_Dj4j_machine_logshint) }}</p>
        <p v-if="machine.logs.length === 0">{{ t(EN_jyjP_machine_logsempty) }}</p>
        <ol v-else class="logs">
          <li v-for="(entry, index) in machine.logs" :key="`${entry.time}-${index}`" :class="['log', entry.level]">
            <span>{{ t(LOG_LEVEL_LABELS[entry.level]) }}</span>
            <time :datetime="entry.time">{{ timeText(entry.time) }}</time>
            <span>{{ entry.message }}</span>
          </li>
        </ol>
      </template>
    </section>
  </main>
</template>
