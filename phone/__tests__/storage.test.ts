import * as Keychain from 'react-native-keychain';
import {
  clearSessionTokens,
  loadSession,
  saveSession,
  type SisterSession,
} from '../src/storage';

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

describe('Keychain session storage', () => {
  beforeEach(async () => {
    jest.clearAllMocks();
    await Keychain.resetGenericPassword();
  });

  it('saves and loads refresh token and Hub/App metadata', async () => {
    const session: SisterSession = {
      hubUrl: 'https://hub.example.com',
      appId: 'fyi.ollinone.helpwiki',
      appUrl: 'https://help.hub.example.com',
      refreshToken: 'refresh-123',
    };

    await saveSession(session);
    expect(Keychain.setGenericPassword).toHaveBeenCalledWith(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify(session),
      expect.objectContaining({service: 'fyi.ollinone.helpwiki.mobile'}),
    );

    const loaded = await loadSession();
    expect(loaded).toEqual(session);
  });

  it('returns null when nothing is stored or stored data is corrupt', async () => {
    expect(await loadSession()).toBeNull();

    (Keychain.getGenericPassword as jest.Mock).mockResolvedValueOnce({
      username: 'fyi.ollinone.helpwiki.mobile',
      password: '{not-json',
    });
    expect(await loadSession()).toBeNull();
  });

  it('clears the refresh token on sign-out while preserving Hub/App metadata', async () => {
    await saveSession({
      hubUrl: 'https://hub.example.com',
      appId: 'fyi.ollinone.helpwiki',
      appUrl: 'https://help.hub.example.com',
      refreshToken: 'refresh-123',
    });

    await clearSessionTokens();

    const loaded = await loadSession();
    expect(loaded).toEqual({
      hubUrl: 'https://hub.example.com',
      appId: 'fyi.ollinone.helpwiki',
      appUrl: 'https://help.hub.example.com',
      refreshToken: undefined,
    });
  });
});
