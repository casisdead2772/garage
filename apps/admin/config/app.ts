export const appConfig = {
  name: "Garage",
  domain: "garage.example",
  api: {
    // API_INTERNAL_URL overrides the default, e.g. in the development container.
    internalUrl: process.env.API_INTERNAL_URL
      || (process.env.NODE_ENV === "production" ? "http://api:8080" : "http://localhost:18080"),
  },
  regional: {
    // Interface language. It is Russian although the target region is Poland.
    locale: "ru-RU",
    language: "ru",
    timeZone: "Europe/Warsaw",
    timeZoneLabel: "Варшава",
    currency: "PLN",
    phonePrefix: "+48",
    phoneExample: "+48501002003",
  },
} as const;
