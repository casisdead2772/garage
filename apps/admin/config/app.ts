export const appConfig = {
  name: process.env.NEXT_PUBLIC_APP_NAME || "Garage",
  domain: process.env.NEXT_PUBLIC_APP_DOMAIN || "garage.example",
  api: {
    // API_INTERNAL_URL overrides the default, e.g. in the development container.
    internalUrl: process.env.API_INTERNAL_URL
      || (process.env.NODE_ENV === "production" ? "http://api:8080" : "http://localhost:18080"),
  },
  regional: {
    locale: process.env.NEXT_PUBLIC_LOCALE || "ru-RU",
    language: process.env.NEXT_PUBLIC_LANGUAGE || "ru",
    timeZone: process.env.NEXT_PUBLIC_TIME_ZONE || "Europe/Warsaw",
    timeZoneLabel: process.env.NEXT_PUBLIC_TIME_ZONE_LABEL || "Варшава",
    currency: process.env.NEXT_PUBLIC_CURRENCY || "PLN",
    countryCode: process.env.NEXT_PUBLIC_COUNTRY_CODE || "PL",
    phonePrefix: process.env.NEXT_PUBLIC_PHONE_PREFIX || "+48",
    phoneMask: process.env.NEXT_PUBLIC_PHONE_MASK || "+48 ### ### ###",
    phoneExample: process.env.NEXT_PUBLIC_PHONE_EXAMPLE || "+48 501 002 003",
  },
} as const;
