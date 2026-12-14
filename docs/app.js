import { createApiReference } from "https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.88.0/esm.js";

createApiReference("#app", {
  url: "/docs/openapi.yaml",
  theme: "bluePlanet",
  withDefaultFonts: false,
});
