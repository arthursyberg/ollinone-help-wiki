import React from 'react';
import {
  ActivityIndicator,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import {
  formatSavedDate,
  groupHelpPages,
  type SavedCopy,
} from '../savedCopy';
import {useThemeColors} from '../theme';

export interface ContentsScreenProps {
  savedCopy: SavedCopy | null;
  syncing: boolean;
  offlineMessage: string | null;
  authRefusalMessage: string | null;
  onSelectPage: (slug: string) => void;
  onSignInAgain?: () => void;
  onRefresh?: () => void;
}

export function ContentsScreen({
  savedCopy,
  syncing,
  offlineMessage,
  authRefusalMessage,
  onSelectPage,
  onSignInAgain,
  onRefresh,
}: ContentsScreenProps) {
  const theme = useThemeColors();
  const groups = savedCopy ? groupHelpPages(savedCopy.pages) : [];

  return (
    <ScrollView
      style={[styles.scroll, {backgroundColor: theme.background}]}
      contentContainerStyle={styles.container}>
      <Text
        accessibilityRole="header"
        allowFontScaling={true}
        style={[styles.title, {color: theme.text}]}>
        Contents
      </Text>

      {authRefusalMessage ? (
        <View
          accessibilityRole="alert"
          style={[
            styles.banner,
            {backgroundColor: theme.warningBg, borderColor: theme.border},
          ]}>
          <Text
            allowFontScaling={true}
            style={[styles.bannerText, {color: theme.warningText}]}>
            {authRefusalMessage}
          </Text>
          {onSignInAgain ? (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Sign in again"
              style={[styles.bannerButton, {backgroundColor: theme.primary}]}
              onPress={onSignInAgain}>
              <Text
                allowFontScaling={true}
                style={[styles.bannerButtonText, {color: theme.primaryText}]}>
                Sign in again
              </Text>
            </Pressable>
          ) : null}
        </View>
      ) : null}

      {!authRefusalMessage && offlineMessage ? (
        <View
          accessibilityRole="alert"
          style={[
            styles.banner,
            {backgroundColor: theme.surface, borderColor: theme.border},
          ]}>
          <Text
            allowFontScaling={true}
            style={[styles.bannerText, {color: theme.text}]}>
            {offlineMessage}
          </Text>
          {savedCopy ? (
            <Text
              allowFontScaling={true}
              style={[styles.savedDate, {color: theme.mutedText}]}>
              Saved Copy from {formatSavedDate(savedCopy.savedAt)}
            </Text>
          ) : null}
          {onRefresh ? (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Try again"
              style={[styles.secondaryButton, {borderColor: theme.border}]}
              onPress={onRefresh}>
              <Text
                allowFontScaling={true}
                style={[styles.secondaryButtonText, {color: theme.text}]}>
                Try again
              </Text>
            </Pressable>
          ) : null}
        </View>
      ) : null}

      {!authRefusalMessage && !offlineMessage && savedCopy ? (
        <Text
          allowFontScaling={true}
          style={[styles.savedDate, {color: theme.mutedText}]}>
          Saved Copy updated {formatSavedDate(savedCopy.savedAt)}
        </Text>
      ) : null}

      {syncing && !savedCopy ? (
        <View style={styles.loadingRow}>
          <ActivityIndicator size="small" color={theme.primary} />
          <Text
            allowFontScaling={true}
            style={[styles.body, {color: theme.mutedText}]}>
            Loading Help Pages…
          </Text>
        </View>
      ) : null}

      {groups.length > 0 ? (
        groups.map(group => (
          <View key={group.group} style={styles.groupSection}>
            <Text
              accessibilityRole="header"
              allowFontScaling={true}
              style={[styles.groupTitle, {color: theme.mutedText}]}>
              {group.group}
            </Text>
            {group.pages.map(page => (
              <Pressable
                key={page.slug}
                accessibilityRole="button"
                accessibilityLabel={page.title}
                style={[
                  styles.pageRow,
                  {
                    backgroundColor: theme.surface,
                    borderColor: theme.border,
                  },
                ]}
                onPress={() => onSelectPage(page.slug)}>
                <Text
                  allowFontScaling={true}
                  style={[styles.pageTitle, {color: theme.text}]}>
                  {page.title}
                </Text>
              </Pressable>
            ))}
          </View>
        ))
      ) : !syncing ? (
        <Text
          allowFontScaling={true}
          style={[styles.body, {color: theme.mutedText}]}>
          Your Saved Copy of Help Pages will appear here.
        </Text>
      ) : null}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  scroll: {
    flex: 1,
  },
  container: {
    padding: 20,
    gap: 12,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
  },
  body: {
    fontSize: 16,
    lineHeight: 22,
  },
  savedDate: {
    fontSize: 13,
    marginBottom: 4,
  },
  banner: {
    borderWidth: 1,
    borderRadius: 8,
    padding: 14,
    gap: 8,
  },
  bannerText: {
    fontSize: 14,
    lineHeight: 20,
  },
  bannerButton: {
    borderRadius: 6,
    paddingVertical: 10,
    paddingHorizontal: 14,
    alignSelf: 'flex-start',
  },
  bannerButtonText: {
    fontSize: 14,
    fontWeight: '600',
  },
  secondaryButton: {
    borderWidth: 1,
    borderRadius: 6,
    paddingVertical: 8,
    paddingHorizontal: 12,
    alignSelf: 'flex-start',
  },
  secondaryButtonText: {
    fontSize: 14,
    fontWeight: '600',
  },
  loadingRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  groupSection: {
    marginTop: 8,
    gap: 8,
  },
  groupTitle: {
    fontSize: 14,
    fontWeight: '700',
    textTransform: 'uppercase',
    letterSpacing: 0.5,
  },
  pageRow: {
    borderWidth: 1,
    borderRadius: 8,
    paddingVertical: 14,
    paddingHorizontal: 16,
  },
  pageTitle: {
    fontSize: 16,
    fontWeight: '600',
  },
});
