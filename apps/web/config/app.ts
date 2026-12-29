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
    mapLocale: process.env.NEXT_PUBLIC_MAP_LOCALE || "ru_RU",
    currency: process.env.NEXT_PUBLIC_CURRENCY || "PLN",
    timeZone: process.env.NEXT_PUBLIC_TIME_ZONE || "Europe/Warsaw",
    countryCode: process.env.NEXT_PUBLIC_COUNTRY_CODE || "PL",
    phonePrefix: process.env.NEXT_PUBLIC_PHONE_PREFIX || "+48",
    phoneMask: process.env.NEXT_PUBLIC_PHONE_MASK || "+48 ### ### ###",
    phoneExample: process.env.NEXT_PUBLIC_PHONE_EXAMPLE || "+48 501 002 003",
    /** Prefilled in the form of a new service; its centre is defaultMapCenter. */
    defaultCity: process.env.NEXT_PUBLIC_DEFAULT_CITY || "Warszawa",
    defaultMapCenter: {
      latitude: Number(process.env.NEXT_PUBLIC_DEFAULT_MAP_LATITUDE || 52.2297),
      longitude: Number(process.env.NEXT_PUBLIC_DEFAULT_MAP_LONGITUDE || 21.0122),
      zoom: Number(process.env.NEXT_PUBLIC_DEFAULT_MAP_ZOOM || 11),
    },
  },
} as const;
