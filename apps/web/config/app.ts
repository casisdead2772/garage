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
    mapLocale: "ru_RU",
    currency: "PLN",
    timeZone: "Europe/Warsaw",
    countryCode: "PL",
    phonePrefix: "+48",
    phoneExample: "+48501002003",
    /** Prefilled in the form of a new service; its centre is defaultMapCenter. */
    defaultCity: "Warszawa",
    defaultMapCenter: {
      latitude: 52.2297,
      longitude: 21.0122,
      zoom: 11,
    },
  },
} as const;
