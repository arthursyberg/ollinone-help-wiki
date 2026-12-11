import AsyncStorage from '@react-native-async-storage/async-storage';
import {refresh} from 'react-native-app-auth';
import * as Keychain from 'react-native-keychain';
import {syncHelpPages} from '../src/pagesSync';
import {loadSavedCopy, saveSavedCopy, type HelpPage} from '../src/savedCopy';
import {loadSession, saveSession, type SisterSession} from '../src/storage';
import {idTokenWith} from '../testing/idToken';

jest.mock('react-native-app-auth', () => ({
  authorize: jest.fn(),
  refresh: jest.fn(),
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

jest.mock('@react-native-async-storage/async-storage', () => {
  const store = new Map<string, string>();
  return {
    getItem: jest.fn(async (key: string) => store.get(key) ?? null),
    setItem: jest.fn(async (key: string, value: string) => {
      store.set(key, value);
    }),
    removeItem: jest.fn(async (key: string) => {
      store.delete(key);
    }),
    __clear: () => store.clear(),
  };
});

const baseSession: SisterSession = {
  hubUrl: 'https://hub.example.com',
  appId: 'fyi.ollinone.helpwiki',
  appUrl: 'https://help.example.com',
  refreshToken: 'refresh-1',
};

const existingPage: HelpPage = {
  slug: 'signing-in',
  title: 'Signing in',
  group: 'For everyone',
  order: 1,
  release: '2026.12.0',
  markdown: '# Signing in\n\nOld copy.',
};

const updatedPage: HelpPage = {
  ...existingPage,
  markdown: '# Signing in\n\nUpdated copy.',
};

describe('syncHelpPages', () => {
  const originalFetch = globalThis.fetch;

  beforeEach(async () => {
    jest.clearAllMocks();
    (AsyncStorage as unknown as {__clear: () => void}).__clear();
    await Keychain.resetGenericPassword();
    await saveSession(baseSession);
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it('never sends the access token anywhere when the App address is unknown', async () => {
    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });
    const fetchMock = jest.fn();
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    const result = await syncHelpPages({...baseSession, appUrl: undefined});

    expect(result.status).toBe('offline');
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('refreshes token, persists rotated refreshToken, sends If-None-Match, and atomically updates Saved Copy on 200', async () => {
    await saveSavedCopy({
      pages: [existingPage],
      etag: '"etag-1"',
      savedAt: '2026-12-10T00:00:00.000Z',
    });

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
      idToken: idTokenWith({app_url: 'https://wiki.example.com'}),
    });

    const fetchMock = jest.fn(async () => ({
      ok: true,
      status: 200,
      headers: {
        get: (name: string) =>
          name.toLowerCase() === 'etag' ? '"etag-2"' : null,
      },
      text: async () => JSON.stringify({pages: [updatedPage]}),
    }));
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    const result = await syncHelpPages(baseSession);

    expect(refresh).toHaveBeenCalledWith(
      expect.objectContaining({
        issuer: 'https://hub.example.com/oidc',
        clientId: 'phone:fyi.ollinone.helpwiki',
      }),
      {refreshToken: 'refresh-1'},
    );
    expect(fetchMock).toHaveBeenCalledWith(
      'https://wiki.example.com/phone/pages',
      expect.objectContaining({
        headers: {
          Authorization: 'Bearer access-2',
          'If-None-Match': '"etag-1"',
        },
      }),
    );

    expect(result.status).toBe('synced');
    if (result.status === 'synced') {
      expect(result.notModified).toBe(false);
      expect(result.savedCopy.pages).toEqual([updatedPage]);
      expect(result.savedCopy.etag).toBe('"etag-2"');
      expect(result.session.refreshToken).toBe('refresh-2');
    }

    const storedSession = await loadSession();
    expect(storedSession?.refreshToken).toBe('refresh-2');
    const storedCopy = await loadSavedCopy();
    expect(storedCopy?.pages).toEqual([updatedPage]);
    expect(storedCopy?.etag).toBe('"etag-2"');
  });

  it('keeps existing pages and updates savedAt on 304 Not Modified', async () => {
    await saveSavedCopy({
      pages: [existingPage],
      etag: '"etag-1"',
      savedAt: '2026-12-10T00:00:00.000Z',
    });

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });

    globalThis.fetch = jest.fn(async () => ({
      ok: false,
      status: 304,
      headers: {
        get: () => null,
      },
      text: async () => '',
    })) as unknown as typeof fetch;

    const result = await syncHelpPages(baseSession);

    expect(result.status).toBe('synced');
    if (result.status === 'synced') {
      expect(result.notModified).toBe(true);
      expect(result.savedCopy.pages).toEqual([existingPage]);
      expect(result.savedCopy.etag).toBe('"etag-1"');
      expect(result.savedCopy.savedAt).not.toBe('2026-12-10T00:00:00.000Z');
    }
  });

  it('does not overwrite Saved Copy when /phone/pages returns truncated JSON, and keeps refreshToken intact', async () => {
    await saveSavedCopy({
      pages: [existingPage],
      etag: '"etag-1"',
      savedAt: '2026-12-10T00:00:00.000Z',
    });

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });

    globalThis.fetch = jest.fn(async () => ({
      ok: true,
      status: 200,
      headers: {get: () => '"etag-bad"'},
      text: async () => '{"pages": [{"slug": "broken"',
    })) as unknown as typeof fetch;

    const result = await syncHelpPages(baseSession);

    expect(result.status).toBe('offline');
    expect((await loadSavedCopy())?.pages).toEqual([existingPage]);
    expect((await loadSession())?.refreshToken).toBe('refresh-2');
  });

  it('keeps refreshToken intact and returns Saved Copy on network error or 5xx Tunnel failure', async () => {
    await saveSavedCopy({
      pages: [existingPage],
      etag: '"etag-1"',
      savedAt: '2026-12-10T00:00:00.000Z',
    });

    (refresh as jest.Mock).mockRejectedValueOnce(
      new Error('Network request failed'),
    );

    const networkResult = await syncHelpPages(baseSession);
    expect(networkResult.status).toBe('offline');
    expect(networkResult.savedCopy?.pages).toEqual([existingPage]);
    expect((await loadSession())?.refreshToken).toBe('refresh-1');

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });
    globalThis.fetch = jest.fn(async () => ({
      ok: false,
      status: 502,
      headers: {get: () => null},
      text: async () => 'Bad Gateway',
    })) as unknown as typeof fetch;

    const tunnelResult = await syncHelpPages(baseSession);
    expect(tunnelResult.status).toBe('offline');
    expect(tunnelResult.savedCopy?.pages).toEqual([existingPage]);
    expect((await loadSession())?.refreshToken).toBe('refresh-2');
  });

  it.each([
    {
      name: 'disconnected phone',
      err: Object.assign(new Error('invalid_grant: phone disconnected'), {
        code: 'invalid_grant',
      }),
      pattern: /disconnected/i,
    },
    {
      name: 'deleted or restricted User',
      err: Object.assign(new Error('invalid_grant: user restricted'), {
        code: 'invalid_grant',
      }),
      pattern: /access|restricted/i,
    },
    {
      name: '30-day expiry',
      err: Object.assign(new Error('invalid_grant: token expired after 30 days'), {
        code: 'invalid_grant',
      }),
      pattern: /30 days|expired/i,
    },
    {
      name: 'rotated-token loss',
      err: Object.assign(new Error('invalid_grant: refresh token already used'), {
        code: 'invalid_grant',
      }),
      pattern: /replaced|already/i,
    },
    {
      name: 'HTTP 400 token refusal',
      err: new Error('Token refresh failed with HTTP 400'),
      pattern: /sign in again/i,
    },
  ])(
    'clears tokens and keeps Saved Copy on explicit auth refusal ($name)',
    async ({err, pattern}) => {
      await saveSavedCopy({
        pages: [existingPage],
        etag: '"etag-1"',
        savedAt: '2026-12-10T00:00:00.000Z',
      });

      (refresh as jest.Mock).mockRejectedValueOnce(err);

      const result = await syncHelpPages(baseSession);

      expect(result.status).toBe('auth_refused');
      if (result.status === 'auth_refused') {
        expect(result.message).toMatch(pattern);
        expect(result.savedCopy?.pages).toEqual([existingPage]);
      }

      const storedSession = await loadSession();
      expect(storedSession?.hubUrl).toBe('https://hub.example.com');
      expect(storedSession?.refreshToken).toBeUndefined();
      expect((await loadSavedCopy())?.pages).toEqual([existingPage]);
    },
  );

  it('clears tokens and keeps Saved Copy when /phone/pages returns 401', async () => {
    await saveSavedCopy({
      pages: [existingPage],
      etag: '"etag-1"',
      savedAt: '2026-12-10T00:00:00.000Z',
    });

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });

    globalThis.fetch = jest.fn(async () => ({
      ok: false,
      status: 401,
      headers: {get: () => null},
      text: async () => 'unauthorized',
    })) as unknown as typeof fetch;

    const result = await syncHelpPages(baseSession);

    expect(result.status).toBe('auth_refused');
    expect((await loadSession())?.refreshToken).toBeUndefined();
    expect((await loadSavedCopy())?.pages).toEqual([existingPage]);
  });
});
