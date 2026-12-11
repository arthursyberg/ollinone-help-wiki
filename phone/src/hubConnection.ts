export const APP_ID = 'fyi.ollinone.helpwiki';

export interface NormalizeHubOptions {
  allowInsecureHttp?: boolean;
}

export type NormalizeHubResult =
  | {ok: true; hubUrl: string}
  | {ok: false; error: string};

export type ParseQrResult =
  | {ok: true; hubUrl: string; appId: string}
  | {ok: false; error: string};

function isInsecureAllowed(options?: NormalizeHubOptions): boolean {
  if (typeof options?.allowInsecureHttp === 'boolean') {
    return options.allowInsecureHttp;
  }
  return typeof __DEV__ !== 'undefined' && __DEV__;
}

/**
 * Normalizes and validates a Hub address entered manually or decoded from a QR code.
 * Bare domains default to https://; trailing slashes are stripped; plain http:// is
 * rejected unless allowInsecureHttp (or __DEV__) is enabled.
 */
export function normalizeHubAddress(
  rawInput: string,
  options?: NormalizeHubOptions,
): NormalizeHubResult {
  const trimmed = rawInput.trim();
  if (!trimmed) {
    return {ok: false, error: 'Enter your Hub address.'};
  }

  const hasScheme = /^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(trimmed);
  const candidate = hasScheme ? trimmed : `https://${trimmed}`;

  if (/^http:\/\//i.test(candidate) && !isInsecureAllowed(options)) {
    return {
      ok: false,
      error: 'Your Hub address must use https:// in release builds.',
    };
  }

  if (!/^https?:\/\//i.test(candidate)) {
    return {
      ok: false,
      error: 'Enter a valid Hub address (for example, hub.example.com).',
    };
  }

  let parsed: URL;
  try {
    parsed = new URL(candidate);
  } catch {
    return {
      ok: false,
      error: 'Enter a valid Hub address (for example, hub.example.com).',
    };
  }

  if (!parsed.hostname) {
    return {
      ok: false,
      error: 'Enter a valid Hub address (for example, hub.example.com).',
    };
  }

  const normalized = candidate.replace(/\/+$/, '');
  return {ok: true, hubUrl: normalized};
}

function extractFieldsFromQr(rawPayload: string): {
  hub?: string;
  app?: string;
} | null {
  const trimmed = rawPayload.trim();
  if (!trimmed) {
    return null;
  }

  if (trimmed.startsWith('{')) {
    try {
      const parsed = JSON.parse(trimmed) as Record<string, unknown>;
      const hub =
        typeof parsed.hub === 'string'
          ? parsed.hub
          : typeof parsed.hubUrl === 'string'
          ? parsed.hubUrl
          : typeof parsed.url === 'string'
          ? parsed.url
          : undefined;
      const app =
        typeof parsed.app === 'string'
          ? parsed.app
          : typeof parsed.appId === 'string'
          ? parsed.appId
          : typeof parsed.id === 'string'
          ? parsed.id
          : undefined;
      return {hub, app};
    } catch {
      return null;
    }
  }

  try {
    const uri = new URL(trimmed);
    const hubParam =
      uri.searchParams.get('hub') ?? uri.searchParams.get('hubUrl');
    const appParam =
      uri.searchParams.get('app') ??
      uri.searchParams.get('appId') ??
      uri.searchParams.get('id');
    const hub =
      hubParam ??
      (uri.protocol === 'http:' || uri.protocol === 'https:'
        ? uri.origin
        : undefined);
    return {hub, app: appParam ?? undefined};
  } catch {
    return null;
  }
}

/**
 * Parses and validates a Hub QR code payload, verifying the App ID matches
 * `fyi.ollinone.helpwiki` and normalizing the Hub address.
 */
export function parseHubQrPayload(
  rawPayload: string,
  options?: NormalizeHubOptions,
): ParseQrResult {
  const fields = extractFieldsFromQr(rawPayload);
  if (!fields || !fields.hub) {
    return {
      ok: false,
      error: 'This QR code is not a valid OllinOne Hub connection code.',
    };
  }

  if (fields.app !== APP_ID) {
    return {
      ok: false,
      error: `This QR code is not for Help Wiki (${APP_ID}).`,
    };
  }

  const normalized = normalizeHubAddress(fields.hub, options);
  if (!normalized.ok) {
    return normalized;
  }

  return {
    ok: true,
    hubUrl: normalized.hubUrl,
    appId: APP_ID,
  };
}
