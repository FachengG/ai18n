import { createRoot } from "react-dom/client";
import { App, type Catalogs } from "./App";
import "./styles.css";

const rootElement = document.getElementById("root");
if (!rootElement) throw new Error("missing #root");
const root = createRoot(rootElement);

// Catalogs come from the Python backend so locale files can carry JSONC
// review comments without breaking the frontend build.
fetch("/api/i18n", { headers: { "Accept-Language": "en-US" } })
  .then((response) => {
    if (!response.ok) throw new Error("catalog request failed");
    return response.json() as Promise<{ source_locale: string; locales: Catalogs }>;
  })
  .then((payload) => {
    rootElement.removeAttribute("aria-busy");
    root.render(<App catalogs={payload.locales} />);
  })
  .catch(() => {
    // ai18n-ignore
    rootElement.textContent = "Could not load translations. Start the backend and reload.";
  });
