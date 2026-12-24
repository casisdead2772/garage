const GENERATED_IMAGE_FILENAME = /^[A-Za-z0-9][A-Za-z0-9_-]{0,199}\.(?:jpg|png|webp)$/;

export function isSafeGeneratedImageFilename(filename: string): boolean {
  return GENERATED_IMAGE_FILENAME.test(filename);
}

export function servicePointImageUrl(value: string | null | undefined): string | null {
  if (!value) return null;

  const localMatch = /^\/uploads\/([^/]+)$/.exec(value);
  if (localMatch) {
    const filename = localMatch[1];
    if (!filename) return null;
    return isSafeGeneratedImageFilename(filename)
      ? `/api/service-point-images/${encodeURIComponent(filename)}`
      : null;
  }

  try {
    const url = new URL(value);
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : null;
  } catch {
    return null;
  }
}
