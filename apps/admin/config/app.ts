export const appConfig = {
  name: "Garage",
  domain: "garage.example",
  api: {
    internalUrl: process.env.NODE_ENV === "production" ? "http://api:8080" : "http://localhost:18080",
  },
  regional: {
    locale: "pl-PL",
    language: "pl",
    phonePrefix: "+48",
    phoneExample: "+48501002003",
  },
} as const;
