import {refreshWithHub} from './auth';
import {
  loadSavedCopy,
  parsePagesResponse,
  saveSavedCopy,
  type SavedCopy,
} from './savedCopy';
import {clearSessionTokens, type SisterSession} from './storage';

export type SyncPagesResult =
  | {
      status: 'synced';
      savedCopy: SavedCopy;
      session: SisterSession;
      notModified: boolean;
    }
  | {
      status: 'offline';
      message: string;
      savedCopy: SavedCopy | null;
      session: SisterSession;
    }
  | {
      status: 'auth_refused';
      message: string;
      savedCopy: SavedCopy | null;
    };

/**
 * Refreshes the OIDC access token, fetches `GET /phone/pages` with
 * `If-None-Match`, and atomically updates the Saved Copy in AsyncStorage
 * only after a full JSON response parses cleanly.
 */
export async function syncHelpPages(
  session: SisterSession,
): Promise<SyncPagesResult> {
  const existingCopy = await loadSavedCopy();
  const refreshResult = await refreshWithHub(session);

  if (!refreshResult.ok) {
    if (refreshResult.kind === 'auth_refused') {
      return {
        status: 'auth_refused',
        message: refreshResult.message,
        savedCopy: existingCopy,
      };
    }
    return {
      status: 'offline',
      message: refreshResult.message,
      savedCopy: existingCopy,
      session,
    };
  }

  const activeSession = refreshResult.session;
  if (!activeSession.appUrl) {
    // Never fall back to another address: it would be handed the access token.
    return {
      status: 'offline',
      message: 'Your Hub did not say where Help Wiki is. Try again later.',
      savedCopy: existingCopy,
      session: activeSession,
    };
  }
  const baseUrl = activeSession.appUrl.replace(/\/+$/, '');
  const headers: Record<string, string> = {
    Authorization: `Bearer ${refreshResult.accessToken}`,
  };
  if (existingCopy?.etag) {
    headers['If-None-Match'] = existingCopy.etag;
  }

  let response: Response;
  try {
    response = await fetch(`${baseUrl}/phone/pages`, {headers});
  } catch {
    return {
      status: 'offline',
      message: 'Could not reach your Hub. Showing your Saved Copy.',
      savedCopy: existingCopy,
      session: activeSession,
    };
  }

  if (response.status === 401) {
    await clearSessionTokens();
    return {
      status: 'auth_refused',
      message:
        'Your Hub did not accept this sign-in. Sign in again to reconnect. Your Saved Copy is still available offline.',
      savedCopy: existingCopy,
    };
  }

  const responseEtag =
    response.headers.get('etag') ?? response.headers.get('ETag') ?? undefined;

  if (response.status === 304) {
    if (existingCopy) {
      const refreshedCopy: SavedCopy = {
        pages: existingCopy.pages,
        etag: responseEtag ?? existingCopy.etag,
        savedAt: new Date().toISOString(),
      };
      await saveSavedCopy(refreshedCopy);
      return {
        status: 'synced',
        savedCopy: refreshedCopy,
        session: activeSession,
        notModified: true,
      };
    }
    return {
      status: 'offline',
      message: 'Could not load Help Pages. Try again shortly.',
      savedCopy: null,
      session: activeSession,
    };
  }

  if (!response.ok) {
    return {
      status: 'offline',
      message: 'Could not reach Help Wiki right now. Showing your Saved Copy.',
      savedCopy: existingCopy,
      session: activeSession,
    };
  }

  try {
    const bodyText = await response.text();
    const pages = parsePagesResponse(bodyText);
    const nextCopy: SavedCopy = {
      pages,
      etag: responseEtag,
      savedAt: new Date().toISOString(),
    };
    await saveSavedCopy(nextCopy);
    return {
      status: 'synced',
      savedCopy: nextCopy,
      session: activeSession,
      notModified: false,
    };
  } catch {
    return {
      status: 'offline',
      message:
        'Received an incomplete response from Help Wiki. Showing your Saved Copy.',
      savedCopy: existingCopy,
      session: activeSession,
    };
  }
}
