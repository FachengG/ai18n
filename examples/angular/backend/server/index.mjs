// Start the Express API for the Angular + Node.js Mini Vending example.
import { createApp } from "./app.mjs";

const port = Number(process.env.PORT || 3000);
const host = process.env.HOST || "127.0.0.1";

createApp().listen(port, host, () => {
  console.log(`Mini Vending Express API listening on http://${host}:${port}`);
});
