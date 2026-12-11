import {authorize, revoke, type AuthConfiguration} from 'react-native-app-auth';
import {APP_ID} from './hubConnection';
import {
  clearSessionTokens,
  saveSession,
  type SisterSession,
} from './storage';

export const OIDC_CLIENT_ID = `phone:${APP_ID}`;
export const OIDC_REDIRECT_URI = 'fyi.ollinone.helpwiki.mobile://auth/callback';

export type SignInResult =
  | {ok: true; session: SisterSession; accessToken: string}
  | {ok: false; error: string};

function buildAuthConfig(hubUrl: string): AuthConfiguration {
  return {
    issuer: hubUrl,
    clientId: OIDC_CLIENT_ID,
    redirectUrl: OIDC_REDIRECT_URI,
    scopes: ['openid', 'offline_access'],
    usePKCE: true,
    dangerouslyAllowInsecureHttpRequests: hubUrl.startsWith('http://'),
  };
}

/**
 * Runs OIDC authorization code + PKCE in the system browser sheet via
 * react-native-app-auth. The Sister App never sees passwords or 2FA codes.
 */
export async function signInWithHub(hubUrl: string): Promise<SignInResult> {
  try {
    const result = await authorize(buildAuthConfig(hubUrl));
    if (!result.refreshToken) {
      return {
        ok: false,
        error: 'The Hub did not return a refresh token. Try signing in again.',
      };
    }

    const appUrl =
      typeof result.tokenAdditionalParameters?.app_url === 'string'
        ? result.tokenAdditionalParameters.app_url
        : undefined;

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
