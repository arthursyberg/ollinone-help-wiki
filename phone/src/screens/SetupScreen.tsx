import React, {useState} from 'react';
import {
  Pressable,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import {
  Camera,
  useCameraDevice,
  useCameraPermission,
  useObjectOutput,
  type ScannedCode,
  type ScannedObject,
} from 'react-native-vision-camera';
import {
  normalizeHubAddress,
  parseHubQrPayload,
} from '../hubConnection';
import {sharedStyles} from '../theme';

export interface SetupScreenProps {
  allowInsecureHttp?: boolean;
  onHubConfigured: (hubUrl: string) => void;
}

export function SetupScreen({
  allowInsecureHttp,
  onHubConfigured,
}: SetupScreenProps) {
  const [address, setAddress] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [scanning, setScanning] = useState(false);

  const device = useCameraDevice('back');
  const {hasPermission, requestPermission} = useCameraPermission();

  const objectOutput = useObjectOutput({
    types: ['qr'],
    onObjectsScanned: (objects: ScannedObject[]) => {
      const code = objects.find(
        (obj): obj is ScannedCode =>
          'value' in obj && typeof (obj as ScannedCode).value === 'string',
      );
      if (!code?.value) {
        return;
      }
      const parsed = parseHubQrPayload(code.value, {allowInsecureHttp});
      if (!parsed.ok) {
        setError(parsed.error);
        return;
      }
      setError(null);
      setScanning(false);
      onHubConfigured(parsed.hubUrl);
    },
  });

  const handleManualSubmit = () => {
    const normalized = normalizeHubAddress(address, {allowInsecureHttp});
    if (!normalized.ok) {
      setError(normalized.error);
      return;
    }
    setError(null);
    onHubConfigured(normalized.hubUrl);
  };

  const handleStartScan = async () => {
    setError(null);
    if (!hasPermission) {
      const granted = await requestPermission();
      if (!granted) {
        setError(
          'Camera permission is required to scan the Hub QR code. You can type the Hub address instead.',
        );
        return;
      }
    }
    setScanning(true);
  };

  return (
    <View style={sharedStyles.container}>
      <Text style={sharedStyles.title}>Connect to your Hub</Text>
      <Text style={sharedStyles.body}>
        Open "Connect phone" in your Hub and scan the QR code, or enter your
        Hub's address below.
      </Text>

      {error ? (
        <Text accessibilityRole="alert" style={sharedStyles.errorText}>
          {error}
        </Text>
      ) : null}

      {scanning ? (
        <View style={styles.scannerContainer}>
          {device ? (
            <Camera
              style={styles.camera}
              device={device}
              isActive={scanning}
              outputs={[objectOutput]}
            />
          ) : (
            <Text style={sharedStyles.body}>
              No camera available on this device.
            </Text>
          )}
          <Pressable
            accessibilityRole="button"
            style={sharedStyles.secondaryButton}
            onPress={() => setScanning(false)}>
            <Text style={sharedStyles.secondaryButtonText}>
              Enter address instead
            </Text>
          </Pressable>
        </View>
      ) : (
        <>
          <Pressable
            accessibilityRole="button"
            style={sharedStyles.primaryButton}
            onPress={handleStartScan}>
            <Text style={sharedStyles.primaryButtonText}>Scan QR code</Text>
          </Pressable>

          <TextInput
            accessibilityLabel="Hub address"
            style={sharedStyles.input}
            value={address}
            onChangeText={setAddress}
            placeholder="hub.example.com"
            autoCapitalize="none"
            autoCorrect={false}
            keyboardType="url"
            returnKeyType="done"
            onSubmitEditing={handleManualSubmit}
          />

          <Pressable
            accessibilityRole="button"
            style={sharedStyles.secondaryButton}
            onPress={handleManualSubmit}>
            <Text style={sharedStyles.secondaryButtonText}>Continue</Text>
          </Pressable>
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  scannerContainer: {
    flex: 1,
    gap: 12,
  },
  camera: {
    flex: 1,
    borderRadius: 8,
    overflow: 'hidden',
  },
});
