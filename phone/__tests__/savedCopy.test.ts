import AsyncStorage from '@react-native-async-storage/async-storage';
import {
  GROUP_ORDER,
  SAVED_COPY_STORAGE_KEY,
  groupHelpPages,
  loadSavedCopy,
  parsePagesResponse,
  saveSavedCopy,
  type HelpPage,
  type SavedCopy,
} from '../src/savedCopy';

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

const samplePages: HelpPage[] = [
  {
    slug: 'when-something-breaks',
    title: 'When something breaks',
    group: 'For Admins',
    order: 8,
    release: '2026.12.0',
    markdown: '# When something breaks\n\nCheck the Tunnel.',
  },
  {
    slug: 'signing-in',
    title: 'Signing in',
    group: 'For everyone',
    order: 1,
    release: '2026.12.0',
    markdown: '# Signing in\n\nUse your password.',
  },
  {
    slug: 'make-your-first-app',
    title: 'Make your first App',
    group: 'For App Authors',
    order: 13,
    release: '2026.12.0',
    markdown: '# Make your first App\n\nStart from `ollinone.yaml`.',
  },
];

describe('Saved Copy persistence and parsing', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    (
      AsyncStorage as unknown as {__clear: () => void}
    ).__clear();
  });

  it('parses a valid /phone/pages JSON payload', () => {
    const raw = JSON.stringify({pages: samplePages});
    expect(parsePagesResponse(raw)).toEqual(samplePages);
  });

  it('throws on truncated JSON or invalid page shape so existing Saved Copy is not overwritten', () => {
    expect(() => parsePagesResponse('{"pages": [')).toThrow();
    expect(() => parsePagesResponse('{"notPages": []}')).toThrow();
    expect(() =>
      parsePagesResponse(
        JSON.stringify({pages: [{slug: 'x', title: 123}]}),
      ),
    ).toThrow();
  });

  it('saves and loads a Saved Copy in AsyncStorage', async () => {
    const copy: SavedCopy = {
      pages: samplePages,
      etag: '"abc123"',
      savedAt: '2026-12-11T05:00:00.000Z',
    };

    await saveSavedCopy(copy);
    expect(AsyncStorage.setItem).toHaveBeenCalledWith(
      SAVED_COPY_STORAGE_KEY,
      JSON.stringify(copy),
    );

    const loaded = await loadSavedCopy();
    expect(loaded).toEqual(copy);
  });

  it('returns null when stored Saved Copy JSON is corrupt', async () => {
    await AsyncStorage.setItem(SAVED_COPY_STORAGE_KEY, '{corrupt');
    expect(await loadSavedCopy()).toBeNull();
  });

  it('groups Help Pages in spec order and sorts each group by order', () => {
    const unsorted: HelpPage[] = [
      {...samplePages[2]},
      {
        slug: 'your-security',
        title: 'Your security',
        group: 'For everyone',
        order: 2,
        release: '2026.12.0',
        markdown: '# Your security',
      },
      {...samplePages[0]},
      {...samplePages[1]},
    ];

    const grouped = groupHelpPages(unsorted);
    expect(grouped.map(g => g.group)).toEqual(GROUP_ORDER);
    expect(grouped[0].pages.map(p => p.slug)).toEqual([
      'signing-in',
      'your-security',
    ]);
    expect(grouped[1].pages.map(p => p.slug)).toEqual(['when-something-breaks']);
    expect(grouped[2].pages.map(p => p.slug)).toEqual(['make-your-first-app']);
  });
});
