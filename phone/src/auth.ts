import {
  authorize,
  refresh,
  revoke,
  type AuthConfiguration,
} from 'react-native-app-auth';
import {Platform} from 'react-native';
import {APP_ID} from './hubConnection';
import {
  clearSessionTokens,
  saveSession,
  type SisterSession,
} from './storage';

export const OIDC_CLIENT_ID = `phone:${APP_ID}`;
// The one return address the Hub accepts: the manifest's sisterApp.id, then
// `:/signed-in`.
export const OIDC_REDIRECT_URI = 'fyi.ollinone.helpwiki.mobile:/signed-in';

export type SignInResult =
  | {ok: true; session: SisterSession; accessToken: string}
  | {ok: false; error: string};

export type RefreshResult =
  | {ok: true; session: SisterSession; accessToken: string}
  | {ok: false; kind: 'offline'; message: string}
  | {ok: false; kind: 'auth_refused'; message: string};

function buildAuthConfig(hubUrl: string): AuthConfiguration {
  return {
    issuer: `${hubUrl}/oidc`,
    clientId: OIDC_CLIENT_ID,
    redirectUrl: OIDC_REDIRECT_URI,
    scopes: ['openid', 'profile', 'offline_access'],
    usePKCE: true,
    dangerouslyAllowInsecureHttpRequests: hubUrl.startsWith('http://'),
  };
}

/**
 * The phone's name, which the Hub requires at sign-in and shows under the
 * User's connected phones.
 */
export function deviceName(): string {
  if (Platform.OS === 'android') {
    const model = Platform.constants.Model?.trim();
    return model ? model.slice(0, 100) : 'Android phone';
  }
  return Platform.OS === 'ios' && Platform.isPad ? 'iPad' : 'iPhone';
}

const BASE64URL =
  'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';

/**
 * Decodes base64url to one character per byte. Addresses are ASCII, so
 * UTF-8 in other claims does not matter.
 */
function decodeBase64Url(text: string): string {
  let out = '';
  let bits = 0;
  let held = 0;
  for (const char of text) {
    const value = BASE64URL.indexOf(char);
    if (value < 0) {
      throw new Error('not base64url');
    }
    held = held * 64 + value;
    bits += 6;
    if (bits >= 8) {
      bits -= 8;
      const unit = 2 ** bits;
      out += String.fromCharCode(Math.floor(held / unit));
      held %= unit;
    }
  }
  return out;
}

/**
 * The App's address, from the `app_url` claim of an ID token. The token came
 * straight from the Hub's token endpoint, so its signature is not checked
 * again here.
 */
export function appUrlFromIdToken(idToken?: string): string | undefined {
  const payload = idToken?.split('.')[1];
  if (!payload) {
    return undefined;
  }
  try {
    const claims = JSON.parse(decodeBase64Url(payload)) as {
      app_url?: unknown;
    };
    return typeof claims.app_url === 'string' &&
      /^https?:\/\//.test(claims.app_url)
      ? claims.app_url
      : undefined;
  } catch {
    return undefined;
  }
}

/**
 * Runs OIDC authorization code + PKCE in the system browser sheet via
 * react-native-app-auth. The Sister App never sees passwords or 2FA codes.
 */
export async function signInWithHub(hubUrl: string): Promise<SignInResult> {
  try {
    const result = await authorize({
      ...buildAuthConfig(hubUrl),
      additionalParameters: {device_name: deviceName()},
    });
    if (!result.refreshToken) {
      return {
        ok: false,
        error: 'The Hub did not return a refresh token. Try signing in again.',
      };
    }

    const appUrl = appUrlFromIdToken(result.idToken);
    if (!appUrl) {
      return {
        ok: false,
        error:
          'The Hub did not say where Help Wiki is. Ask an Admin to check that the Hub is up to date, then try again.',
      };
    }

    const session: SisterSession = {
      hubUrl,
      appId: APP_ID,
      appUrl,
      refreshToken: result.refreshToken,
    };

    await saveSession(session);
    return {
      ok: true,
      session,
      accessToken: result.accessToken,
    };
  } catch (err) {
    const message =
      err instanceof Error && err.message
        ? err.message
        : 'Sign-in could not be completed.';
    return {ok: false, error: message};
  }
}

/**
 * Revokes the refresh token on the Hub (best-effort) and clears tokens from
 * Keychain while keeping the Hub address for future sign-ins.
 */
export async function signOutFromHub(
  session: SisterSession,
): Promise<SisterSession | null> {
  if (session.refreshToken) {
    try {
      await revoke(buildAuthConfig(session.hubUrl), {
        tokenToRevoke: session.refreshToken,
        sendClientId: true,
      });
    } catch {
      // Best-effort revocation; local tokens are still cleared below.
    }
  }
  return clearSessionTokens();
}

function classifyRefreshRefusal(err: unknown): string | null {
  const code =
    typeof err === 'object' &&
    err !== null &&
    'code' in err &&
    typeof (err as {code?: unknown}).code === 'string'
      ? (err as {code: string}).code.toLowerCase()
      : '';
  const message =
    err instanceof Error && err.message ? err.message.toLowerCase() : '';
  const combined = `${code} ${message}`;

  const isAuthRefusal =
    combined.includes('invalid_grant') ||
    combined.includes('invalid_token') ||
    combined.includes('unauthorized_client') ||
    combined.includes('access_denied') ||
    combined.includes('invalid_client') ||
    /\b(400|401)\b/.test(combined);

  if (!isAuthRefusal) {
    return null;
  }

  if (combined.includes('disconnect') || combined.includes('revoked')) {
    return 'This phone was disconnected from your Hub. Sign in again to reconnect. Your Saved Copy is still available offline.';
  }
  if (combined.includes('restrict') || combined.includes('deleted')) {
    return 'Your account no longer has access to Help Wiki on this Hub. Sign in again if an Admin restored your access. Your Saved Copy is still available offline.';
  }
  if (combined.includes('30 day') || combined.includes('expired')) {
    return 'Your sign-in expired after 30 days without opening the app. Sign in again to get the latest Help Pages. Your Saved Copy is still available offline.';
  }
  if (combined.includes('rotated') || combined.includes('already used')) {
    return 'Your sign-in token is no longer valid because it was already replaced. Sign in again to reconnect. Your Saved Copy is still available offline.';
  }

  return 'Your Hub refused the sign-in (this phone may have been disconnected, access restricted, 30 days passed, or the token was already replaced). Sign in again to reconnect. Your Saved Copy is still available offline.';
}

/**
 * Refreshes the access token using the stored refresh token, persisting any
 * rotated refresh token immediately. Network/Tunnel errors keep the refresh
 * token intact; explicit Hub auth refusals clear tokens while keeping the
 * Hub address and Saved Copy.
 */
export async function refreshWithHub(
  session: SisterSession,
): Promise<RefreshResult> {
  if (!session.refreshToken) {
    return {
      ok: false,
      kind: 'auth_refused',
      message:
        'You are not signed in to your Hub. Sign in again to get the latest Help Pages. Your Saved Copy is still available offline.',
    };
  }

  try {
    const result = await refresh(buildAuthConfig(session.hubUrl), {
      refreshToken: session.refreshToken,
    });

    const nextAppUrl = appUrlFromIdToken(result.idToken) ?? session.appUrl;

    const nextSession: SisterSession = {
      ...session,
      appUrl: nextAppUrl,
      refreshToken: result.refreshToken || session.refreshToken,
    };

    if (
      nextSession.refreshToken !== session.refreshToken ||
      nextSession.appUrl !== session.appUrl
    ) {
      await saveSession(nextSession);
    }

    return {
      ok: true,
      session: nextSession,
      accessToken: result.accessToken,
    };
  } catch (err) {
    const refusalMessage = classifyRefreshRefusal(err);
    if (refusalMessage) {
      await clearSessionTokens();
      return {
        ok: false,
        kind: 'auth_refused',
        message: refusalMessage,
      };
    }

    return {
      ok: false,
      kind: 'offline',
      message: 'Could not reach your Hub. Showing your Saved Copy.',
    };
  }
}
