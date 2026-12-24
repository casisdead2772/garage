export const appConfig = {
  name: "Garage",
  domain: "garage.example",
  api: {
    internalUrl: process.env.NODE_ENV === "production" ? "http://api:8080" : "http://localhost:18080",
  },
  regional: {
    locale: "pl-PL",
    language: "pl",
    mapLocale: "pl_PL",
    currency: "PLN",
    timeZone: "Europe/Warsaw",
    phonePrefix: "+48",
    phoneExample: "+48501002003",
    defaultMapCenter: {
      latitude: 52.2297,
      longitude: 21.0122,
      zoom: 11,
    },
  },
} as const;
