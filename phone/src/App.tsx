import React, {useEffect, useState} from 'react';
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
import {colors} from './theme';

export type AuthState =
  | {status: 'loading'}
  | {status: 'setup'}
  | {status: 'signIn'; hubUrl: string}
  | {status: 'authenticated'; session: SisterSession};

export type AuthenticatedTab = 'contents' | 'page' | 'settings';

export interface AppProps {
  allowInsecureHttp?: boolean;
}

export function App({allowInsecureHttp}: AppProps) {
  const [authState, setAuthState] = useState<AuthState>({status: 'loading'});
  const [activeTab, setActiveTab] = useState<AuthenticatedTab>('contents');

  useEffect(() => {
    let active = true;
    loadSession()
      .then(session => {
        if (!active) {
          return;
        }
        if (!session) {
          setAuthState({status: 'setup'});
          return;
        }
        if (session.refreshToken) {
          setAuthState({status: 'authenticated', session});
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
  }, []);

  const handleHubConfigured = async (hubUrl: string) => {
    await saveSession({hubUrl, appId: APP_ID});
    setAuthState({status: 'signIn', hubUrl});
  };

  const handleSignedIn = (session: SisterSession) => {
    setActiveTab('contents');
    setAuthState({status: 'authenticated', session});
  };

  const handleChangeHub = async () => {
    await resetSession();
    setAuthState({status: 'setup'});
  };

  const handleSignOut = async (session: SisterSession) => {
    const next = await signOutFromHub(session);
    setAuthState({
      status: 'signIn',
      hubUrl: next?.hubUrl ?? session.hubUrl,
    });
  };

  const DEFAULT_METRICS = {
    frame: {x: 0, y: 0, width: 390, height: 844},
    insets: {top: 0, left: 0, right: 0, bottom: 0},
  };

  return (
    <SafeAreaProvider initialMetrics={initialWindowMetrics ?? DEFAULT_METRICS}>
      <SafeAreaView style={styles.root}>
        {authState.status === 'loading' ? (
          <View style={styles.center}>
            <ActivityIndicator size="large" color={colors.primary} />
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
            onSignedIn={handleSignedIn}
            onChangeHub={handleChangeHub}
          />
        ) : null}

        {authState.status === 'authenticated' ? (
          <View style={styles.shell}>
            <View style={styles.content}>
              {activeTab === 'contents' ? <ContentsScreen /> : null}
              {activeTab === 'page' ? <PageScreen /> : null}
              {activeTab === 'settings' ? (
                <SettingsScreen
                  session={authState.session}
                  onSignOut={() => handleSignOut(authState.session)}
                  onChangeHub={handleChangeHub}
                />
              ) : null}
            </View>

            <View style={styles.tabBar}>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('contents')}>
                <Text
                  style={[
                    styles.tabText,
                    activeTab === 'contents' && styles.tabTextActive,
                  ]}>
                  Contents
                </Text>
              </Pressable>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('page')}>
                <Text
                  style={[
                    styles.tabText,
                    activeTab === 'page' && styles.tabTextActive,
                  ]}>
                  Help Page
                </Text>
              </Pressable>
              <Pressable
                accessibilityRole="button"
                style={styles.tabButton}
                onPress={() => setActiveTab('settings')}>
                <Text
                  style={[
                    styles.tabText,
                    activeTab === 'settings' && styles.tabTextActive,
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
    backgroundColor: colors.background,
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
    borderTopColor: colors.border,
    backgroundColor: colors.surface,
  },
  tabButton: {
    flex: 1,
    paddingVertical: 14,
    alignItems: 'center',
  },
  tabText: {
    fontSize: 14,
    color: colors.mutedText,
    fontWeight: '500',
  },
  tabTextActive: {
    color: colors.primary,
    fontWeight: '700',
  },
});

export default App;
