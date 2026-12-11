import React, {useCallback, useEffect, useState} from 'react';
import {
  ActivityIndicator,
  Pressable,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import {
  initialWindowMetrics,
  SafeAreaProvider,
  SafeAreaView,
} from 'react-native-safe-area-context';
import {signOutFromHub} from './auth';
import {APP_ID} from './hubConnection';
import {syncHelpPages} from './pagesSync';
import {loadSavedCopy, type SavedCopy} from './savedCopy';
import {ContentsScreen} from './screens/ContentsScreen';
import {PageScreen} from './screens/PageScreen';
import {SettingsScreen} from './screens/SettingsScreen';
import {SetupScreen} from './screens/SetupScreen';
import {SignInScreen} from './screens/SignInScreen';
import {
  loadSession,
  resetSession,
  saveSession,
  type SisterSession,
} from './storage';
import {useThemeColors} from './theme';

export type AuthState =
  | {status: 'loading'}
  | {status: 'setup'}
  | {status: 'signIn'; hubUrl: string; notice?: string | null}
  | {status: 'ready'; session: SisterSession};

export type AuthenticatedTab = 'contents' | 'page' | 'settings';

export interface AppProps {
  allowInsecureHttp?: boolean;
}

const DEFAULT_METRICS = {
  frame: {x: 0, y: 0, width: 390, height: 844},
  insets: {top: 0, left: 0, right: 0, bottom: 0},
};

export function App({allowInsecureHttp}: AppProps) {
  const theme = useThemeColors();
  const [authState, setAuthState] = useState<AuthState>({status: 'loading'});
  const [activeTab, setActiveTab] = useState<AuthenticatedTab>('contents');
  const [savedCopy, setSavedCopy] = useState<SavedCopy | null>(null);
  const [selectedSlug, setSelectedSlug] = useState<string | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [offlineMessage, setOfflineMessage] = useState<string | null>(null);
  const [authRefusalMessage, setAuthRefusalMessage] = useState<string | null>(
    null,
  );

  const runSync = useCallback(async (session: SisterSession) => {
    setSyncing(true);
    try {
      const result = await syncHelpPages(session);
      if (result.status === 'synced') {
        setSavedCopy(result.savedCopy);
        setOfflineMessage(null);
        setAuthRefusalMessage(null);
        setAuthState({status: 'ready', session: result.session});
        return;
      }
      if (result.status === 'offline') {
        setSavedCopy(result.savedCopy);
        setOfflineMessage(result.message);
        setAuthRefusalMessage(null);
        setAuthState({status: 'ready', session: result.session});
        return;
      }
      // Explicit auth refusal: tokens already cleared in Keychain.
      setOfflineMessage(null);
      if (result.savedCopy && result.savedCopy.pages.length > 0) {
        setSavedCopy(result.savedCopy);
        setAuthRefusalMessage(result.message);
        setAuthState({
          status: 'ready',
          session: {...session, refreshToken: undefined},
        });
      } else {
        setAuthRefusalMessage(null);
        setAuthState({
          status: 'signIn',
          hubUrl: session.hubUrl,
          notice: result.message,
        });
      }
    } finally {
      setSyncing(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    Promise.all([loadSession(), loadSavedCopy()])
      .then(([session, existingCopy]) => {
        if (!active) {
          return;
        }
        if (existingCopy) {
          setSavedCopy(existingCopy);
        }
        if (!session) {
          setAuthState({status: 'setup'});
          return;
        }
        if (session.refreshToken) {
          setAuthState({status: 'ready', session});
          runSync(session);
          return;
        }
        setAuthState({status: 'signIn', hubUrl: session.hubUrl});
      })
      .catch(() => {
        if (active) {
          setAuthState({status: 'setup'});
        }
      });
    return () => {
      active = false;
    };
  }, [runSync]);

  const handleHubConfigured = async (hubUrl: string) => {
    await saveSession({hubUrl, appId: APP_ID});
    setAuthState({status: 'signIn', hubUrl});
  };

  const handleSignedIn = (session: SisterSession) => {
    setActiveTab('contents');
    setAuthRefusalMessage(null);
    setOfflineMessage(null);
    setAuthState({status: 'ready', session});
    runSync(session);
  };

  const handleChangeHub = async () => {
    await resetSession();
    setSelectedSlug(null);
    setOfflineMessage(null);
    setAuthRefusalMessage(null);
    setAuthState({status: 'setup'});
  };

  const handleSignOut = async (session: SisterSession) => {
    const next = await signOutFromHub(session);
    setAuthRefusalMessage(null);
    setOfflineMessage(null);
    setAuthState({
      status: 'signIn',
      hubUrl: next?.hubUrl ?? session.hubUrl,
    });
  };

  const handleSelectPage = (slug: string) => {
    setSelectedSlug(slug);
    setActiveTab('page');
  };

  const selectedPage =
    savedCopy?.pages.find(p => p.slug === selectedSlug) ?? null;

  return (
    <SafeAreaProvider initialMetrics={initialWindowMetrics ?? DEFAULT_METRICS}>
      <SafeAreaView style={[styles.root, {backgroundColor: theme.background}]}>
        {authState.status === 'loading' ? (
          <View style={styles.center}>
            <ActivityIndicator size="large" color={theme.primary} />
          </View>
        ) : null}

        {authState.status === 'setup' ? (
          <SetupScreen
            allowInsecureHttp={allowInsecureHttp}
            onHubConfigured={handleHubConfigured}
          />
        ) : null}

        {authState.status === 'signIn' ? (
          <SignInScreen
            hubUrl={authState.hubUrl}
            notice={authState.notice}
            onSignedIn={handleSignedIn}
            onChangeHub={handleChangeHub}
          />
        ) : null}

        {authState.status === 'ready' ? (
          <View style={styles.shell}>
            <View style={styles.content}>
              {activeTab === 'contents' ? (
                <ContentsScreen
                  savedCopy={savedCopy}
                  syncing={syncing}
                  offlineMessage={offlineMessage}
                  authRefusalMessage={authRefusalMessage}
                  onSelectPage={handleSelectPage}
                  onSignInAgain={() =>
                    setAuthState({
                      status: 'signIn',
                      hubUrl: authState.session.hubUrl,
                      notice: authRefusalMessage,
                    })
                  }
                  onRefresh={
                    authState.session.refreshToken
                      ? () => runSync(authState.session)
                      : undefined
                  }
                />
              ) : null}
              {activeTab === 'page' ? (
                <PageScreen
                  page={selectedPage}
                  savedAt={savedCopy?.savedAt}
                  onNavigatePage={handleSelectPage}
                  onBackToContents={() => setActiveTab('contents')}
                />
              ) : null}
              {activeTab === 'settings' ? (
                <SettingsScreen
                  session={authState.session}
                  savedCopy={savedCopy}
                  isSignedIn={Boolean(authState.session.refreshToken)}
                  onSignOut={() => handleSignOut(authState.session)}
                  onSignInAgain={() =>
                    setAuthState({
                      status: 'signIn',
                      hubUrl: authState.session.hubUrl,
                      notice: authRefusalMessage,
                    })
                  }
                  onChangeHub={handleChangeHub}
                />
              ) : null}
            </View>

            <View
              style={[
                styles.tabBar,
                {
                  borderTopColor: theme.border,
                  backgroundColor: theme.surface,
                },
              ]}>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('contents')}>
                <Text
                  allowFontScaling={true}
                  style={[
                    styles.tabText,
                    {color: theme.mutedText},
                    activeTab === 'contents' && [
                      styles.tabTextActive,
                      {color: theme.primary},
                    ],
                  ]}>
                  Contents
                </Text>
              </Pressable>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('page')}>
                <Text
                  allowFontScaling={true}
                  style={[
                    styles.tabText,
                    {color: theme.mutedText},
                    activeTab === 'page' && [
                      styles.tabTextActive,
                      {color: theme.primary},
                    ],
                  ]}>
                  Help Page
                </Text>
              </Pressable>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('settings')}>
                <Text
                  allowFontScaling={true}
                  style={[
                    styles.tabText,
                    {color: theme.mutedText},
                    activeTab === 'settings' && [
                      styles.tabTextActive,
                      {color: theme.primary},
                    ],
                  ]}>
                  Settings
                </Text>
              </Pressable>
            </View>
          </View>
        ) : null}
      </SafeAreaView>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
  },
  center: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  shell: {
    flex: 1,
  },
  content: {
    flex: 1,
  },
  tabBar: {
    flexDirection: 'row',
    borderTopWidth: 1,
  },
  tabButton: {
    flex: 1,
    paddingVertical: 14,
    alignItems: 'center',
  },
  tabText: {
    fontSize: 14,
    fontWeight: '500',
  },
  tabTextActive: {
    fontWeight: '700',
  },
});

export default App;
