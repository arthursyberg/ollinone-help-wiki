import * as Keychain from 'react-native-keychain';

export const KEYCHAIN_SERVICE = 'fyi.ollinone.helpwiki.mobile';

export interface SisterSession {
  hubUrl: string;
  appId: string;
  appUrl?: string;
  refreshToken?: string;
}

/**
 * Persists Hub/App metadata and (when signed in) the OIDC refresh token
 * in the OS Keychain / Keystore.
 */
export async function saveSession(session: SisterSession): Promise<void> {
  await Keychain.setGenericPassword(
    KEYCHAIN_SERVICE,
    JSON.stringify(session),
    {service: KEYCHAIN_SERVICE},
  );
}

/**
 * Loads the persisted Sister App session from Keychain / Keystore, or null
 * if none exists or the stored payload cannot be parsed.
 */
export async function loadSession(): Promise<SisterSession | null> {
  const credentials = await Keychain.getGenericPassword({
    service: KEYCHAIN_SERVICE,
  });
  if (!credentials) {
    return null;
  }

  try {
    const parsed = JSON.parse(credentials.password) as Partial<SisterSession>;
    if (
      typeof parsed.hubUrl !== 'string' ||
      typeof parsed.appId !== 'string'
    ) {
      return null;
    }
    return {
      hubUrl: parsed.hubUrl,
      appId: parsed.appId,
      appUrl: typeof parsed.appUrl === 'string' ? parsed.appUrl : undefined,
      refreshToken:
        typeof parsed.refreshToken === 'string'
          ? parsed.refreshToken
          : undefined,
    };
  } catch {
    return null;
  }
}

/**
 * Removes the refresh token from Keychain / Keystore while keeping the
 * Hub/App metadata so signing back in does not require another QR scan.
 */
export async function clearSessionTokens(): Promise<SisterSession | null> {
  const existing = await loadSession();
  if (!existing) {
    return null;
  }
  const next: SisterSession = {
    hubUrl: existing.hubUrl,
    appId: existing.appId,
    appUrl: existing.appUrl,
    refreshToken: undefined,
  };
  await saveSession(next);
  return next;
}

/**
 * Completely removes the stored Hub and session data (e.g. when switching Hubs).
 */
export async function resetSession(): Promise<void> {
  await Keychain.resetGenericPassword({service: KEYCHAIN_SERVICE});
}
