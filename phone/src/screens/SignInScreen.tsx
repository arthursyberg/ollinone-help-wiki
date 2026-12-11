import React, {useState} from 'react';
import {ActivityIndicator, Pressable, Text, View} from 'react-native';
import {signInWithHub} from '../auth';
import {type SisterSession} from '../storage';
import {colors, sharedStyles} from '../theme';

export interface SignInScreenProps {
  hubUrl: string;
  notice?: string | null;
  onSignedIn: (session: SisterSession) => void;
  onChangeHub: () => void;
}

export function SignInScreen({
  hubUrl,
  notice,
  onSignedIn,
  onChangeHub,
}: SignInScreenProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSignIn = async () => {
    setBusy(true);
    setError(null);
    const result = await signInWithHub(hubUrl);
    setBusy(false);
    if (!result.ok) {
      setError(result.error);
      return;
    }
    onSignedIn(result.session);
  };

  return (
    <View style={sharedStyles.container}>
      <Text style={sharedStyles.title}>Sign in to Help Wiki</Text>
      <Text style={sharedStyles.body}>
        Your phone will open your Hub's sign-in page so you can enter your
        password and two-factor code there.
      </Text>

      <View style={sharedStyles.card}>
        <Text style={sharedStyles.body}>Hub</Text>
        <Text>{hubUrl}</Text>
      </View>

      {notice && !error ? (
        <Text accessibilityRole="alert" style={sharedStyles.errorText}>
          {notice}
        </Text>
      ) : null}

      {error ? (
        <Text accessibilityRole="alert" style={sharedStyles.errorText}>
          {error}
        </Text>
      ) : null}

      <Pressable
        accessibilityRole="button"
        disabled={busy}
        style={sharedStyles.primaryButton}
        onPress={handleSignIn}>
        {busy ? (
          <ActivityIndicator color={colors.primaryText} />
        ) : (
          <Text style={sharedStyles.primaryButtonText}>Sign in</Text>
        )}
      </Pressable>

      <Pressable
        accessibilityRole="button"
        disabled={busy}
        style={sharedStyles.secondaryButton}
        onPress={onChangeHub}>
        <Text style={sharedStyles.secondaryButtonText}>Change Hub</Text>
      </Pressable>
    </View>
  );
}
