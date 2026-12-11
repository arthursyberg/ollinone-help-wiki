import React from 'react';
import {Pressable, ScrollView, StyleSheet, Text, View} from 'react-native';
import {MarkdownView} from '../components/MarkdownView';
import {formatSavedDate, type HelpPage} from '../savedCopy';
import {useThemeColors} from '../theme';

export interface PageScreenProps {
  page: HelpPage | null;
  savedAt?: string;
  onNavigatePage: (slug: string) => void;
  onBackToContents: () => void;
}

export function PageScreen({
  page,
  savedAt,
  onNavigatePage,
  onBackToContents,
}: PageScreenProps) {
  const theme = useThemeColors();

  if (!page) {
    return (
      <View style={[styles.emptyContainer, {backgroundColor: theme.background}]}>
        <Text
          accessibilityRole="header"
          allowFontScaling={true}
          style={[styles.title, {color: theme.text}]}>
          Help Page
        </Text>
        <Text
          allowFontScaling={true}
          style={[styles.body, {color: theme.mutedText}]}>
          Select a Help Page from Contents to read it offline.
        </Text>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Back to Contents"
          style={[styles.button, {borderColor: theme.border}]}
          onPress={onBackToContents}>
          <Text
            allowFontScaling={true}
            style={[styles.buttonText, {color: theme.text}]}>
            Back to Contents
          </Text>
        </Pressable>
      </View>
    );
  }

  return (
    <ScrollView
      style={[styles.scroll, {backgroundColor: theme.background}]}
      contentContainerStyle={styles.contentContainer}>
      <MarkdownView
        markdown={page.markdown}
        onNavigatePage={onNavigatePage}
      />

      <View style={[styles.footer, {borderTopColor: theme.border}]}>
        <Text
          allowFontScaling={true}
          style={[styles.footerText, {color: theme.mutedText}]}>
          Checked Release: {page.release}
        </Text>
        {savedAt ? (
          <Text
            allowFontScaling={true}
            style={[styles.footerText, {color: theme.mutedText}]}>
            Saved Copy: {formatSavedDate(savedAt)}
          </Text>
        ) : null}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  scroll: {
    flex: 1,
  },
  contentContainer: {
    padding: 20,
    gap: 16,
  },
  emptyContainer: {
    flex: 1,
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
  button: {
    borderWidth: 1,
    borderRadius: 8,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignSelf: 'flex-start',
  },
  buttonText: {
    fontSize: 16,
    fontWeight: '600',
  },
  footer: {
    marginTop: 16,
    paddingTop: 14,
    borderTopWidth: 1,
    gap: 4,
  },
  footerText: {
    fontSize: 13,
  },
});
