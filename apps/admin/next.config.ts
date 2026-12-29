import { readFileSync } from 'node:fs';
import type { NextConfig } from 'next';

type LocalConfig = {
  name?: string;
  domain?: string;
  regional?: {
    locale?: string;
    language?: string;
    currency?: string;
    timeZone?: string;
    timeZoneLabel?: string;
    countryCode?: string;
    phonePrefix?: string;
    phoneMask?: string;
    phoneExample?: string;
  };
};

function readLocalConfig(): LocalConfig {
  try {
    return JSON.parse(readFileSync('config/app.local.json', 'utf8')) as LocalConfig;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') return {};
    throw error;
  }
}

const local = readLocalConfig();
const nextConfig: NextConfig = {
  output: 'standalone',
  env: {
    NEXT_PUBLIC_APP_NAME: process.env.NEXT_PUBLIC_APP_NAME || local.name || '',
    NEXT_PUBLIC_APP_DOMAIN: process.env.NEXT_PUBLIC_APP_DOMAIN || local.domain || '',
    NEXT_PUBLIC_LOCALE: process.env.NEXT_PUBLIC_LOCALE || local.regional?.locale || '',
    NEXT_PUBLIC_LANGUAGE: process.env.NEXT_PUBLIC_LANGUAGE || local.regional?.language || '',
    NEXT_PUBLIC_CURRENCY: process.env.NEXT_PUBLIC_CURRENCY || local.regional?.currency || '',
    NEXT_PUBLIC_TIME_ZONE: process.env.NEXT_PUBLIC_TIME_ZONE || local.regional?.timeZone || '',
    NEXT_PUBLIC_TIME_ZONE_LABEL: process.env.NEXT_PUBLIC_TIME_ZONE_LABEL || local.regional?.timeZoneLabel || '',
    NEXT_PUBLIC_COUNTRY_CODE: process.env.NEXT_PUBLIC_COUNTRY_CODE || local.regional?.countryCode || '',
    NEXT_PUBLIC_PHONE_PREFIX: process.env.NEXT_PUBLIC_PHONE_PREFIX || local.regional?.phonePrefix || '',
    NEXT_PUBLIC_PHONE_MASK: process.env.NEXT_PUBLIC_PHONE_MASK || local.regional?.phoneMask || '',
    NEXT_PUBLIC_PHONE_EXAMPLE: process.env.NEXT_PUBLIC_PHONE_EXAMPLE || local.regional?.phoneExample || '',
  },
};

export default nextConfig;
