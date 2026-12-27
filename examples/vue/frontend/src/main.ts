import { createApp } from "vue";
import App from "./App.vue";
import type { LocaleCatalogs } from "./i18n/messages";
import "./styles.css";

const target = document.getElementById("app");
if (!target) throw new Error("missing #app");

fetch("/api/i18n", { headers: { "Accept-Language": "en-US" } })
  .then((response) => {
    if (!response.ok) throw new Error("catalog request failed");
    return response.json() as Promise<{ source_locale: string; locales: LocaleCatalogs }>;
  })
  .then((payload) => {
    target.removeAttribute("aria-busy");
    createApp(App, { catalogs: payload.locales }).mount(target);
  })
  .catch(() => {
    // ai18n-ignore
    target.textContent = "Could not load translations. Start the backend and reload.";
  });
