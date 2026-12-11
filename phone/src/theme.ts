import {StyleSheet, useColorScheme} from 'react-native';

export interface ThemeColors {
  background: string;
  surface: string;
  border: string;
  text: string;
  mutedText: string;
  primary: string;
  primaryText: string;
  danger: string;
  warningBg: string;
  warningText: string;
  codeBg: string;
}

export const lightColors: ThemeColors = {
  background: '#ffffff',
  surface: '#f5f5f5',
  border: '#d4d4d4',
  text: '#171717',
  mutedText: '#525252',
  primary: '#1d4ed8',
  primaryText: '#ffffff',
  danger: '#b91c1c',
  warningBg: '#fef3c7',
  warningText: '#92400e',
  codeBg: '#f3f4f6',
};

export const darkColors: ThemeColors = {
  background: '#171717',
  surface: '#262626',
  border: '#404040',
  text: '#f5f5f5',
  mutedText: '#a3a3a3',
  primary: '#60a5fa',
  primaryText: '#0a0a0a',
  danger: '#f87171',
  warningBg: '#451a03',
  warningText: '#fcd34d',
  codeBg: '#262626',
};

export const colors = lightColors;

export function useThemeColors(): ThemeColors {
  return useColorScheme() === 'dark' ? darkColors : lightColors;
}

export const sharedStyles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.background,
    padding: 20,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
    color: colors.text,
    marginBottom: 8,
  },
  body: {
    fontSize: 16,
    color: colors.mutedText,
    marginBottom: 16,
    lineHeight: 22,
  },
  input: {
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 16,
    color: colors.text,
    marginBottom: 12,
  },
  primaryButton: {
    backgroundColor: colors.primary,
    borderRadius: 8,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignItems: 'center',
    marginBottom: 12,
  },
  primaryButtonText: {
    color: colors.primaryText,
    fontSize: 16,
    fontWeight: '600',
  },
  secondaryButton: {
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignItems: 'center',
    marginBottom: 12,
  },
  secondaryButtonText: {
    color: colors.text,
    fontSize: 16,
    fontWeight: '600',
  },
  errorText: {
    color: colors.danger,
    fontSize: 14,
    marginBottom: 12,
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: 8,
    padding: 16,
    marginBottom: 16,
  },
});
