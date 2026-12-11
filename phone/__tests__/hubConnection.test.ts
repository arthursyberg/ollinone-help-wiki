import {
  APP_ID,
  normalizeHubAddress,
  parseHubQrPayload,
} from '../src/hubConnection';

describe('normalizeHubAddress', () => {
  it('prepends https:// to a bare domain and strips trailing slashes', () => {
    expect(normalizeHubAddress('hub.example.com', {allowInsecureHttp: false})).toEqual({
      ok: true,
      hubUrl: 'https://hub.example.com',
    });
    expect(normalizeHubAddress('  https://hub.example.com///  ', {allowInsecureHttp: false})).toEqual({
      ok: true,
      hubUrl: 'https://hub.example.com',
    });
  });

  it('rejects plain http:// in release builds', () => {
    const result = normalizeHubAddress('http://hub.example.com', {
      allowInsecureHttp: false,
    });
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toMatch(/https/i);
    }
  });

  it('allows plain http:// when allowInsecureHttp is true (dev mode)', () => {
    expect(
      normalizeHubAddress('http://localhost:8080/', {
        allowInsecureHttp: true,
      }),
    ).toEqual({
      ok: true,
      hubUrl: 'http://localhost:8080',
    });
  });

  it('rejects empty input and non-http schemes', () => {
    expect(normalizeHubAddress('   ', {allowInsecureHttp: false}).ok).toBe(false);
    expect(normalizeHubAddress('ftp://hub.example.com', {allowInsecureHttp: false}).ok).toBe(false);
    expect(normalizeHubAddress('mailto:user@example.com', {allowInsecureHttp: true}).ok).toBe(false);
  });
});

describe('parseHubQrPayload', () => {
  it('accepts a valid JSON QR payload with matching app ID', () => {
    const payload = JSON.stringify({
      hub: 'https://hub.example.com/',
      app: APP_ID,
    });
    expect(parseHubQrPayload(payload, {allowInsecureHttp: false})).toEqual({
      ok: true,
      hubUrl: 'https://hub.example.com',
      appId: APP_ID,
    });
  });

  it('accepts a valid deep-link URL QR payload with matching app ID', () => {
    const payload = `ollinone://connect?hub=${encodeURIComponent(
      'hub.example.com',
    )}&app=${APP_ID}`;
    expect(parseHubQrPayload(payload, {allowInsecureHttp: false})).toEqual({
      ok: true,
      hubUrl: 'https://hub.example.com',
      appId: APP_ID,
    });
  });

  it('rejects a QR payload with a mismatched or missing app ID', () => {
    const wrongApp = JSON.stringify({
      hub: 'https://hub.example.com',
      app: 'com.other.app',
    });
    const wrongResult = parseHubQrPayload(wrongApp, {allowInsecureHttp: false});
    expect(wrongResult.ok).toBe(false);
    if (!wrongResult.ok) {
      expect(wrongResult.error).toContain(APP_ID);
    }

    const missingApp = JSON.stringify({hub: 'https://hub.example.com'});
    expect(parseHubQrPayload(missingApp, {allowInsecureHttp: false}).ok).toBe(false);
  });

  it('rejects a QR payload with an http:// hub in release builds', () => {
    const payload = JSON.stringify({
      hub: 'http://hub.example.com',
      app: APP_ID,
    });
    expect(parseHubQrPayload(payload, {allowInsecureHttp: false}).ok).toBe(false);
  });

  it('rejects malformed QR payloads', () => {
    expect(parseHubQrPayload('not-valid-qr', {allowInsecureHttp: false}).ok).toBe(false);
  });
});
