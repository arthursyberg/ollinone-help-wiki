import React from 'react';
import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react-native';
import {authorize, revoke} from 'react-native-app-auth';
import * as Keychain from 'react-native-keychain';
import App from '../App';

let capturedOnObjectsScanned:
  | ((objects: Array<{type?: string; value?: string}>) => void)
  | null = null;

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

jest.mock('@react-native-async-storage/async-storage', () => ({
  getItem: jest.fn(async () => null),
  setItem: jest.fn(async () => undefined),
  removeItem: jest.fn(async () => undefined),
}));

describe('Sister App state machine and screens', () => {
  beforeEach(async () => {
    jest.clearAllMocks();
    capturedOnObjectsScanned = null;
    await Keychain.resetGenericPassword();
  });

  it('shows Setup on first launch, normalizes manual Hub entry, and completes OIDC sign-in', async () => {
    (authorize as jest.Mock).mockResolvedValueOnce({
      accessToken: 'access-1',
      refreshToken: 'refresh-1',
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
        issuer: 'https://hub.example.com',
        clientId: 'phone:fyi.ollinone.helpwiki',
        redirectUrl: 'fyi.ollinone.helpwiki.mobile://auth/callback',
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
});
