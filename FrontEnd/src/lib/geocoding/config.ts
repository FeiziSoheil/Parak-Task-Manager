export function getPublicMapTilerApiKey(): string | undefined {
  return process.env.NEXT_PUBLIC_MAPTILER_API_KEY?.trim() || undefined;
}
