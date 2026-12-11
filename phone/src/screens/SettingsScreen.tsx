import React, {useState} from 'react';
import {Pressable, Text, View} from 'react-native';
import {type SisterSession} from '../storage';
import {sharedStyles} from '../theme';

export interface SettingsScreenProps {
  session: SisterSession;
  onSignOut: () => Promise<void>;
  onChangeHub: () => Promise<void>;
}

export function SettingsScreen({
  session,
  onSignOut,
  onChangeHub,
}: SettingsScreenProps) {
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
    <View style={sharedStyles.container}>
      <Text style={sharedStyles.title}>Settings</Text>
      <View style={sharedStyles.card}>
        <Text style={sharedStyles.body}>Connected Hub</Text>
        <Text>{session.hubUrl}</Text>
      </View>

      <Pressable
        accessibilityRole="button"
        disabled={busy}
        style={sharedStyles.primaryButton}
        onPress={handleSignOut}>
        <Text style={sharedStyles.primaryButtonText}>Sign out</Text>
      </Pressable>

      <Pressable
        accessibilityRole="button"
        disabled={busy}
        style={sharedStyles.secondaryButton}
        onPress={handleChangeHub}>
        <Text style={sharedStyles.secondaryButtonText}>Change Hub</Text>
      </Pressable>
    </View>
  );
}
