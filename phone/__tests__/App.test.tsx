import React from 'react';
import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react-native';
import {authorize, refresh, revoke} from 'react-native-app-auth';
import AsyncStorage from '@react-native-async-storage/async-storage';
import * as Keychain from 'react-native-keychain';
import {SAVED_COPY_STORAGE_KEY} from '../src/savedCopy';
import {idTokenWith} from '../testing/idToken';
import App from '../App';

let capturedOnObjectsScanned:
  | ((objects: Array<{type?: string; value?: string}>) => void)
  | null = null;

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

jest.mock('react-native-vision-camera', () => {
  const ReactMock = require('react');
  const {View} = require('react-native');
  return {
    Camera: (props: Record<string, unknown>) =>
      ReactMock.createElement(View, {testID: 'qr-camera', ...props}),
    useCameraDevice: jest.fn(() => ({id: 'back'})),
    useCameraPermission: jest.fn(() => ({
      hasPermission: true,
      requestPermission: jest.fn(async () => true),
    })),
    useObjectOutput: jest.fn(
      (config: {
        onObjectsScanned: (objects: Array<{type?: string; value?: string}>) => void;
      }) => {
        capturedOnObjectsScanned = config.onObjectsScanned;
        return config;
      },
    ),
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

describe('Sister App state machine and screens', () => {
  const originalFetch = globalThis.fetch;

  beforeEach(async () => {
    jest.clearAllMocks();
    capturedOnObjectsScanned = null;
    (AsyncStorage as unknown as {__clear: () => void}).__clear();
    await Keychain.resetGenericPassword();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it('shows Setup on first launch, normalizes manual Hub entry, and completes OIDC sign-in', async () => {
    (authorize as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-1',
      refreshToken: 'refresh-1',
      idToken: idTokenWith({app_url: 'https://help.example.com'}),
    });

    await render(<App allowInsecureHttp={false} />);

    const input = await screen.findByLabelText('Hub address');
    await fireEvent.changeText(input, 'hub.example.com/');
    await fireEvent.press(screen.getByRole('button', {name: 'Continue'}));

    await screen.findByText('https://hub.example.com');
    await fireEvent.press(screen.getByRole('button', {name: 'Sign in'}));

    await screen.findByText('Your Saved Copy of Help Pages will appear here.');
    expect(authorize).toHaveBeenCalledWith(
      expect.objectContaining({
        issuer: 'https://hub.example.com/oidc',
        clientId: 'phone:fyi.ollinone.helpwiki',
        redirectUrl: 'fyi.ollinone.helpwiki.mobile:/signed-in',
        usePKCE: true,
      }),
    );
  });

  it('rejects plain http:// manual entry when allowInsecureHttp is false', async () => {
    await render(<App allowInsecureHttp={false} />);

    const input = await screen.findByLabelText('Hub address');
    await fireEvent.changeText(input, 'http://hub.example.com');
    await fireEvent.press(screen.getByRole('button', {name: 'Continue'}));

    await screen.findByText(/https:\/\//i);
    expect(screen.queryByRole('button', {name: 'Sign in'})).toBeNull();
  });

  it('validates QR codes and rejects mismatched app IDs', async () => {
    await render(<App allowInsecureHttp={false} />);

    const scanBtn = await screen.findByRole('button', {name: 'Scan QR code'});
    await fireEvent.press(scanBtn);

    await screen.findByTestId('qr-camera');
    expect(capturedOnObjectsScanned).not.toBeNull();

    await act(async () => {
      capturedOnObjectsScanned?.([
        {
          type: 'qr',
          value: JSON.stringify({
            hub: 'https://hub.example.com',
            app: 'com.wrong.app',
          }),
        },
      ]);
    });

    await screen.findByText(/fyi\.ollinone\.helpwiki/);

    await act(async () => {
      capturedOnObjectsScanned?.([
        {
          type: 'qr',
          value: JSON.stringify({
            hub: 'https://hub.example.com/',
            app: 'fyi.ollinone.helpwiki',
          }),
        },
      ]);
    });

    await screen.findByText('https://hub.example.com');
    expect(screen.getByRole('button', {name: 'Sign in'})).toBeTruthy();
  });

  it('boots into Contents when signed in and returns to Sign in on sign-out while keeping Hub address', async () => {
    await Keychain.setGenericPassword(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify({
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        refreshToken: 'refresh-existing',
      }),
    );
    (revoke as jest.Mock).mockResolvedValueOnce(undefined);

    await render(<App allowInsecureHttp={false} />);

    await screen.findByText('Your Saved Copy of Help Pages will appear here.');

    await fireEvent.press(screen.getByRole('button', {name: 'Settings'}));
    await screen.findByText('https://hub.example.com');

    await fireEvent.press(screen.getByRole('button', {name: 'Sign out'}));

    await screen.findByRole('button', {name: 'Sign in'});
    expect(screen.getByText('https://hub.example.com')).toBeTruthy();

    await waitFor(async () => {
      const creds = await Keychain.getGenericPassword();
      expect(creds).toBeTruthy();
      if (creds) {
        const parsed = JSON.parse(creds.password);
        expect(parsed.hubUrl).toBe('https://hub.example.com');
        expect(parsed.refreshToken).toBeUndefined();
      }
    });
  });

  it('syncs grouped Help Pages on open, renders Markdown with Checked Release, and navigates <slug>.md links in-app', async () => {
    await Keychain.setGenericPassword(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify({
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        appUrl: 'https://help.example.com',
        refreshToken: 'refresh-existing',
      }),
    );

    (refresh as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-2',
      refreshToken: 'refresh-2',
    });

    globalThis.fetch = jest.fn(async () => ({
      ok: true,
      status: 200,
      headers: {get: () => '"etag-1"'},
      text: async () =>
        JSON.stringify({
          pages: [
            {
              slug: 'signing-in',
              title: 'Signing in',
              group: 'For everyone',
              order: 1,
              release: '2026.12.0',
              markdown:
                '# Signing in\n\nSee [Your security](your-security.md) for 2FA.',
            },
            {
              slug: 'your-security',
              title: 'Your security',
              group: 'For everyone',
              order: 2,
              release: '2026.12.0',
              markdown: '# Your security\n\nKeep your Recovery Kit safe.',
            },
            {
              slug: 'when-something-breaks',
              title: 'When something breaks',
              group: 'For Admins',
              order: 8,
              release: '2026.12.0',
              markdown: '# When something breaks\n\nCheck the Tunnel.',
            },
          ],
        }),
    })) as unknown as typeof fetch;

    await render(<App allowInsecureHttp={false} />);

    await screen.findByText('For everyone');
    expect(screen.getByText('For Admins')).toBeTruthy();

    await fireEvent.press(screen.getByRole('button', {name: 'Signing in'}));

    await screen.findByText(/Checked Release: 2026\.12\.0/);
    expect(screen.getByRole('link', {name: 'Your security'})).toBeTruthy();

    await fireEvent.press(screen.getByRole('link', {name: 'Your security'}));
    await screen.findByText(/Keep your Recovery Kit safe\./);
  });

  it('shows offline banner with saved date and keeps refresh token when network fails', async () => {
    await Keychain.setGenericPassword(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify({
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        refreshToken: 'refresh-existing',
      }),
    );

    await AsyncStorage.setItem(
      SAVED_COPY_STORAGE_KEY,
      JSON.stringify({
        pages: [
          {
            slug: 'when-something-breaks',
            title: 'When something breaks',
            group: 'For Admins',
            order: 8,
            release: '2026.12.0',
            markdown: '# When something breaks\n\nRead this offline.',
          },
        ],
        etag: '"etag-1"',
        savedAt: '2026-12-10T12:00:00.000Z',
      }),
    );

    (refresh as jest.Mock).mockRejectedValueOnce(
      new Error('Network request failed'),
    );

    await render(<App allowInsecureHttp={false} />);

    await screen.findByText(/Could not reach your Hub/i);
    expect(screen.getByText(/Saved Copy from/i)).toBeTruthy();

    await fireEvent.press(
      screen.getByRole('button', {name: 'When something breaks'}),
    );
    await screen.findByText(/Read this offline\./);

    const creds = await Keychain.getGenericPassword();
    expect(creds).toBeTruthy();
    if (creds) {
      expect(JSON.parse(creds.password).refreshToken).toBe('refresh-existing');
    }
  });

  it('prompts to sign in again on explicit auth refusal while still allowing reading the Saved Copy', async () => {
    await Keychain.setGenericPassword(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify({
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        refreshToken: 'refresh-existing',
      }),
    );

    await AsyncStorage.setItem(
      SAVED_COPY_STORAGE_KEY,
      JSON.stringify({
        pages: [
          {
            slug: 'signing-in',
            title: 'Signing in',
            group: 'For everyone',
            order: 1,
            release: '2026.12.0',
            markdown: '# Signing in\n\nSaved offline text.',
          },
        ],
        etag: '"etag-1"',
        savedAt: '2026-12-10T12:00:00.000Z',
      }),
    );

    (refresh as jest.Mock).mockRejectedValueOnce(
      Object.assign(new Error('invalid_grant: phone disconnected'), {
        code: 'invalid_grant',
      }),
    );

    await render(<App allowInsecureHttp={false} />);

    await screen.findByText(/phone was disconnected/i);
    expect(screen.getByRole('button', {name: 'Sign in again'})).toBeTruthy();

    await fireEvent.press(screen.getByRole('button', {name: 'Signing in'}));
    await screen.findByText(/Saved offline text\./);

    await fireEvent.press(screen.getByRole('button', {name: 'Contents'}));
    await fireEvent.press(
      screen.getByRole('button', {name: 'Sign in again'}),
    );

    await screen.findByRole('button', {name: 'Sign in'});
    expect(screen.getByText('https://hub.example.com')).toBeTruthy();
  });

  it('keeps Saved Copy in AsyncStorage after signing out from Settings', async () => {
    await Keychain.setGenericPassword(
      'fyi.ollinone.helpwiki.mobile',
      JSON.stringify({
        hubUrl: 'https://hub.example.com',
        appId: 'fyi.ollinone.helpwiki',
        refreshToken: 'refresh-existing',
      }),
    );

    await AsyncStorage.setItem(
      SAVED_COPY_STORAGE_KEY,
      JSON.stringify({
        pages: [
          {
            slug: 'signing-in',
            title: 'Signing in',
            group: 'For everyone',
            order: 1,
            release: '2026.12.0',
            markdown: '# Signing in\n\nSaved offline text.',
          },
        ],
        etag: '"etag-1"',
        savedAt: '2026-12-10T12:00:00.000Z',
      }),
    );

    (refresh as jest.Mock).mockRejectedValueOnce(
      new Error('Network request failed'),
    );
    (revoke as jest.Mock).mockResolvedValueOnce(undefined);

    await render(<App allowInsecureHttp={false} />);
    await screen.findByText('Signing in');

    await fireEvent.press(screen.getByRole('button', {name: 'Settings'}));
    await screen.findByText('1 Help Page saved');
    await fireEvent.press(screen.getByRole('button', {name: 'Sign out'}));

    await screen.findByRole('button', {name: 'Sign in'});
    expect(await AsyncStorage.getItem(SAVED_COPY_STORAGE_KEY)).not.toBeNull();
  });
});
