import AsyncStorage from '@react-native-async-storage/async-storage';

export const SAVED_COPY_STORAGE_KEY = 'fyi.ollinone.helpwiki.saved_copy.v1';

export const GROUP_ORDER = [
  'For everyone',
  'For Admins',
  'For App Authors',
] as const;

export interface HelpPage {
  slug: string;
  title: string;
  group: string;
  order: number;
  release: string;
  markdown: string;
}

export interface SavedCopy {
  pages: HelpPage[];
  etag?: string;
  savedAt: string;
}

export interface HelpPageGroup {
  group: string;
  pages: HelpPage[];
}

function isHelpPage(value: unknown): value is HelpPage {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.slug === 'string' &&
    candidate.slug.length > 0 &&
    typeof candidate.title === 'string' &&
    typeof candidate.group === 'string' &&
    typeof candidate.order === 'number' &&
    Number.isFinite(candidate.order) &&
    typeof candidate.release === 'string' &&
    typeof candidate.markdown === 'string'
  );
}

/**
 * Parses and validates the raw JSON text from `GET /phone/pages`.
 * Throws if the response is incomplete or malformed so an existing
 * Saved Copy is never overwritten by a partial or corrupt response.
 */
export function parsePagesResponse(raw: string): HelpPage[] {
  const parsed: unknown = JSON.parse(raw);
  if (
    typeof parsed !== 'object' ||
    parsed === null ||
    !Array.isArray((parsed as {pages?: unknown}).pages)
  ) {
    throw new Error('Invalid /phone/pages payload: missing pages array.');
  }

  const pages = (parsed as {pages: unknown[]}).pages;
  if (!pages.every(isHelpPage)) {
    throw new Error('Invalid /phone/pages payload: malformed Help Page.');
  }

  return pages;
}

/**
 * Persists the Saved Copy (`pages`, optional `etag`, and `savedAt`) to AsyncStorage.
 */
export async function saveSavedCopy(copy: SavedCopy): Promise<void> {
  await AsyncStorage.setItem(SAVED_COPY_STORAGE_KEY, JSON.stringify(copy));
}

/**
 * Loads the persisted Saved Copy from AsyncStorage, or returns null if none
 * exists or the stored value is invalid.
 */
export async function loadSavedCopy(): Promise<SavedCopy | null> {
  const raw = await AsyncStorage.getItem(SAVED_COPY_STORAGE_KEY);
  if (!raw) {
    return null;
  }
  try {
    const parsed: unknown = JSON.parse(raw);
    if (
      typeof parsed !== 'object' ||
      parsed === null ||
      !Array.isArray((parsed as {pages?: unknown}).pages) ||
      typeof (parsed as {savedAt?: unknown}).savedAt !== 'string'
    ) {
      return null;
    }
    const candidate = parsed as {
      pages: unknown[];
      etag?: unknown;
      savedAt: string;
    };
    if (!candidate.pages.every(isHelpPage)) {
      return null;
    }
    return {
      pages: candidate.pages,
      etag: typeof candidate.etag === 'string' ? candidate.etag : undefined,
      savedAt: candidate.savedAt,
    };
  } catch {
    return null;
  }
}

/**
 * Groups Help Pages into `For everyone`, `For Admins`, `For App Authors`
 * (plus any additional groups in alphabetical order) sorted by `order`.
 */
export function groupHelpPages(pages: HelpPage[]): HelpPageGroup[] {
  const byGroup = new Map<string, HelpPage[]>();
  for (const page of pages) {
    const list = byGroup.get(page.group) ?? [];
    list.push(page);
    byGroup.set(page.group, list);
  }

  const orderedGroups: HelpPageGroup[] = [];
  for (const group of GROUP_ORDER) {
    const list = byGroup.get(group);
    if (list && list.length > 0) {
      orderedGroups.push({
        group,
        pages: [...list].sort((a, b) => a.order - b.order),
      });
      byGroup.delete(group);
    }
  }

  const extraGroups = Array.from(byGroup.keys()).sort();
  for (const group of extraGroups) {
    const list = byGroup.get(group)!;
    orderedGroups.push({
      group,
      pages: [...list].sort((a, b) => a.order - b.order),
    });
  }

  return orderedGroups;
}

/**
 * Formats an ISO timestamp into a readable local date/time string.
 */
export function formatSavedDate(iso: string): string {
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) {
    return iso;
  }
  return parsed.toLocaleString();
}
