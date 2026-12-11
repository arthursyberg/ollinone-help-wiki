import React, {useState} from 'react';
import {Pressable, StyleSheet, Text, View} from 'react-native';
import {formatSavedDate, type SavedCopy} from '../savedCopy';
import {type SisterSession} from '../storage';
import {useThemeColors} from '../theme';

export interface SettingsScreenProps {
  session: SisterSession;
  savedCopy: SavedCopy | null;
  isSignedIn: boolean;
  onSignOut: () => Promise<void>;
  onSignInAgain: () => void;
  onChangeHub: () => Promise<void>;
}

export function SettingsScreen({
  session,
  savedCopy,
  isSignedIn,
  onSignOut,
  onSignInAgain,
  onChangeHub,
}: SettingsScreenProps) {
  const theme = useThemeColors();
  const [busy, setBusy] = useState(false);

  const handleSignOut = async () => {
    setBusy(true);
    try {
      await onSignOut();
    } finally {
      setBusy(false);
    }
  };

  const handleChangeHub = async () => {
    setBusy(true);
    try {
      await onChangeHub();
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={[styles.container, {backgroundColor: theme.background}]}>
      <Text
        accessibilityRole="header"
        allowFontScaling={true}
        style={[styles.title, {color: theme.text}]}>
        Settings
      </Text>

      <View
        style={[
          styles.card,
          {backgroundColor: theme.surface, borderColor: theme.border},
        ]}>
        <Text
          allowFontScaling={true}
          style={[styles.label, {color: theme.mutedText}]}>
          Connected Hub
        </Text>
        <Text
          allowFontScaling={true}
          style={[styles.value, {color: theme.text}]}>
          {session.hubUrl}
        </Text>
        <Text
          allowFontScaling={true}
          style={[styles.status, {color: theme.mutedText}]}>
          {isSignedIn ? 'Signed in' : 'Signed out — sign in to sync updates'}
        </Text>
      </View>

      <View
        style={[
          styles.card,
          {backgroundColor: theme.surface, borderColor: theme.border},
        ]}>
        <Text
          allowFontScaling={true}
          style={[styles.label, {color: theme.mutedText}]}>
          Saved Copy
        </Text>
        <Text
          allowFontScaling={true}
          style={[styles.value, {color: theme.text}]}>
          {savedCopy
            ? `${savedCopy.pages.length} ${
                savedCopy.pages.length === 1 ? 'Help Page' : 'Help Pages'
              } saved`
            : 'No Saved Copy yet'}
        </Text>
        {savedCopy ? (
          <Text
            allowFontScaling={true}
            style={[styles.status, {color: theme.mutedText}]}>
            Updated {formatSavedDate(savedCopy.savedAt)}
          </Text>
        ) : null}
      </View>

      {isSignedIn ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Sign out"
          disabled={busy}
          style={[styles.primaryButton, {backgroundColor: theme.primary}]}
          onPress={handleSignOut}>
          <Text
            allowFontScaling={true}
            style={[styles.primaryButtonText, {color: theme.primaryText}]}>
            Sign out
          </Text>
        </Pressable>
      ) : (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Sign in"
          disabled={busy}
          style={[styles.primaryButton, {backgroundColor: theme.primary}]}
          onPress={onSignInAgain}>
          <Text
            allowFontScaling={true}
            style={[styles.primaryButtonText, {color: theme.primaryText}]}>
            Sign in
          </Text>
        </Pressable>
      )}

      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Change Hub"
        disabled={busy}
        style={[styles.secondaryButton, {borderColor: theme.border}]}
        onPress={handleChangeHub}>
        <Text
          allowFontScaling={true}
          style={[styles.secondaryButtonText, {color: theme.text}]}>
          Change Hub
        </Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    padding: 20,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
    marginBottom: 16,
  },
  card: {
    borderWidth: 1,
    borderRadius: 8,
    padding: 16,
    marginBottom: 14,
    gap: 4,
  },
  label: {
    fontSize: 13,
    fontWeight: '600',
  },
  value: {
    fontSize: 16,
    fontWeight: '600',
  },
  status: {
    fontSize: 13,
  },
  primaryButton: {
    borderRadius: 8,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignItems: 'center',
    marginBottom: 12,
  },
  primaryButtonText: {
    fontSize: 16,
    fontWeight: '600',
  },
  secondaryButton: {
    borderWidth: 1,
    borderRadius: 8,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignItems: 'center',
    marginBottom: 12,
  },
  secondaryButtonText: {
    fontSize: 16,
    fontWeight: '600',
  },
});
