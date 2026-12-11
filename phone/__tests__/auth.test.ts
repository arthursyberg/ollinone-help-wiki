import {authorize, revoke} from 'react-native-app-auth';
import * as Keychain from 'react-native-keychain';
import {
  OIDC_CLIENT_ID,
  signInWithHub,
  signOutFromHub,
} from '../src/auth';
import {loadSession} from '../src/storage';
import {idTokenWith} from '../testing/idToken';

jest.mock('react-native-app-auth', () => ({
  authorize: jest.fn(),
  revoke: jest.fn(),
}));

jest.mock('react-native-keychain', () => {
  let stored: {username: string; password: string} | false = false;
  return {
    setGenericPassword: jest.fn(async (username: string, password: string) => {
      stored = {username, password};
      return true;
    }),
    getGenericPassword: jest.fn(async () => stored),
    resetGenericPassword: jest.fn(async () => {
      stored = false;
      return true;
    }),
  };
});

describe('OIDC + PKCE sign-in and sign-out', () => {
  beforeEach(async () => {
    jest.clearAllMocks();
    await Keychain.resetGenericPassword();
  });

  it('runs OIDC authorization code + PKCE and persists refresh token + Hub/App metadata', async () => {
    (authorize as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-abc',
      refreshToken: 'refresh-xyz',
      accessTokenExpirationDate: '2026-12-12T00:00:00Z',
      idToken: idTokenWith({app_url: 'https://help.example.com'}),
    });

    const result = await signInWithHub('https://hub.example.com');

    expect(authorize).toHaveBeenCalledWith(
      expect.objectContaining({
        issuer: 'https://hub.example.com/oidc',
        clientId: OIDC_CLIENT_ID,
        redirectUrl: 'fyi.ollinone.helpwiki.mobile:/signed-in',
        usePKCE: true,
        scopes: ['openid', 'profile', 'offline_access'],
        additionalParameters: {device_name: 'iPhone'},
      }),
    );

    expect(result).toEqual({
      ok: true,
      accessToken: 'access-abc',
      session: {
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        appUrl: 'https://help.example.com',
        refreshToken: 'refresh-xyz',
      },
    });

    expect(await loadSession()).toEqual({
      hubUrl: 'https://hub.example.com',
      appId: 'fyi.ollinone.helpwiki',
      appUrl: 'https://help.example.com',
      refreshToken: 'refresh-xyz',
    });
  });

  it('returns an error when the Hub does not issue a refresh token', async () => {
    (authorize as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-abc',
      refreshToken: '',
    });

    const result = await signInWithHub('https://hub.example.com');
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toMatch(/refresh token/i);
    }
  });

  it('refuses a sign-in that does not say where the App is', async () => {
    for (const idToken of [
      undefined,
      'not a token',
      idTokenWith({}),
      idTokenWith({app_url: 'help.example.com'}),
    ]) {
      (authorize as jest.Mock).mockResolvedValueOnce({
        accessToken: 'access-abc',
        refreshToken: 'refresh-xyz',
        idToken,
      });
      const result = await signInWithHub('https://hub.example.com');
      expect(result.ok).toBe(false);
    }
    expect(await loadSession()).toBeNull();
  });

  it('returns an error when the user cancels or OIDC fails', async () => {
    (authorize as jest.Mock).mockRejectedValueOnce(new Error('User cancelled'));

    const result = await signInWithHub('https://hub.example.com');
    expect(result).toEqual({
      ok: false,
      error: 'User cancelled',
    });
  });

  it('revokes the refresh token and clears tokens while keeping Hub metadata on sign-out', async () => {
    (authorize as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-abc',
      refreshToken: 'refresh-xyz',
      idToken: idTokenWith({app_url: 'https://help.example.com'}),
    });
    const signedIn = await signInWithHub('https://hub.example.com');
    expect(signedIn.ok).toBe(true);
    if (!signedIn.ok) {
      return;
    }

    (revoke as jest.Mock).mockResolvedValueOnce(undefined);
    const nextSession = await signOutFromHub(signedIn.session);

    expect(revoke).toHaveBeenCalledWith(
      expect.objectContaining({
        issuer: 'https://hub.example.com/oidc',
        clientId: OIDC_CLIENT_ID,
      }),
      expect.objectContaining({
        tokenToRevoke: 'refresh-xyz',
        sendClientId: true,
      }),
    );

    expect(nextSession).toEqual({
      hubUrl: 'https://hub.example.com',
      appId: 'fyi.ollinone.helpwiki',
      appUrl: 'https://help.example.com',
      refreshToken: undefined,
    });
  });
});
