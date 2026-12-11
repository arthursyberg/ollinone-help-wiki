import React from 'react';
import {
  Linking,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import {useThemeColors, type ThemeColors} from '../theme';

type MarkdownBlock =
  | {type: 'heading'; level: number; text: string}
  | {type: 'paragraph'; text: string}
  | {type: 'list'; ordered: boolean; items: string[]}
  | {type: 'code'; text: string};

type InlineToken =
  | {type: 'text'; text: string}
  | {type: 'bold'; text: string}
  | {type: 'italic'; text: string}
  | {type: 'code'; text: string}
  | {type: 'link'; label: string; href: string};

export interface MarkdownViewProps {
  markdown: string;
  onNavigatePage: (slug: string) => void;
}

const MONOSPACE_FONT = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'monospace',
});

function parseBlocks(markdown: string): MarkdownBlock[] {
  const lines = markdown.replace(/\r\n/g, '\n').split('\n');
  const blocks: MarkdownBlock[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];

    if (line.trim() === '') {
      i += 1;
      continue;
    }

    if (line.trimStart().startsWith('```')) {
      const codeLines: string[] = [];
      i += 1;
      while (i < lines.length && !lines[i].trimStart().startsWith('```')) {
        codeLines.push(lines[i]);
        i += 1;
      }
      if (i < lines.length) {
        i += 1;
      }
      blocks.push({type: 'code', text: codeLines.join('\n')});
      continue;
    }

    const headingMatch = /^(#{1,6})\s+(.*)$/.exec(line);
    if (headingMatch) {
      blocks.push({
        type: 'heading',
        level: headingMatch[1].length,
        text: headingMatch[2].trim(),
      });
      i += 1;
      continue;
    }

    const unorderedMatch = /^[-*]\s+(.*)$/.exec(line);
    if (unorderedMatch) {
      const items: string[] = [unorderedMatch[1].trim()];
      i += 1;
      while (i < lines.length) {
        const nextMatch = /^[-*]\s+(.*)$/.exec(lines[i]);
        if (!nextMatch) {
          break;
        }
        items.push(nextMatch[1].trim());
        i += 1;
      }
      blocks.push({type: 'list', ordered: false, items});
      continue;
    }

    const orderedMatch = /^\d+\.\s+(.*)$/.exec(line);
    if (orderedMatch) {
      const items: string[] = [orderedMatch[1].trim()];
      i += 1;
      while (i < lines.length) {
        const nextMatch = /^\d+\.\s+(.*)$/.exec(lines[i]);
        if (!nextMatch) {
          break;
        }
        items.push(nextMatch[1].trim());
        i += 1;
      }
      blocks.push({type: 'list', ordered: true, items});
      continue;
    }

    const paraLines: string[] = [line.trim()];
    i += 1;
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !lines[i].trimStart().startsWith('```') &&
      !/^(#{1,6})\s+/.test(lines[i]) &&
      !/^[-*]\s+/.test(lines[i]) &&
      !/^\d+\.\s+/.test(lines[i])
    ) {
      paraLines.push(lines[i].trim());
      i += 1;
    }
    blocks.push({type: 'paragraph', text: paraLines.join(' ')});
  }

  return blocks;
}

const INLINE_PATTERN =
  /(\[[^\]]+\]\([^)]+\)|\*\*[^*]+\*\*|`[^`]+`|\*[^*]+\*|_[^_]+_)/g;

function parseInline(text: string): InlineToken[] {
  const tokens: InlineToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;

  INLINE_PATTERN.lastIndex = 0;
  while ((match = INLINE_PATTERN.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({type: 'text', text: text.slice(lastIndex, match.index)});
    }

    const segment = match[0];
    if (segment.startsWith('[')) {
      const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(segment);
      if (linkMatch) {
        const rawLabel = linkMatch[1].replace(/^`|`$/g, '');
        tokens.push({type: 'link', label: rawLabel, href: linkMatch[2].trim()});
      }
    } else if (segment.startsWith('**')) {
      tokens.push({type: 'bold', text: segment.slice(2, -2)});
    } else if (segment.startsWith('`')) {
      tokens.push({type: 'code', text: segment.slice(1, -1)});
    } else if (segment.startsWith('*') || segment.startsWith('_')) {
      tokens.push({type: 'italic', text: segment.slice(1, -1)});
    }

    lastIndex = match.index + segment.length;
  }

  if (lastIndex < text.length) {
    tokens.push({type: 'text', text: text.slice(lastIndex)});
  }

  return tokens;
}

function resolvePageSlug(href: string): string | null {
  const cleaned = href.split('#')[0].replace(/^\.\//, '');
  if (cleaned.endsWith('.md') && !cleaned.includes('://')) {
    return cleaned.slice(0, -3);
  }
  return null;
}

function handleLinkPress(
  href: string,
  onNavigatePage: (slug: string) => void,
): void {
  const slug = resolvePageSlug(href);
  if (slug) {
    onNavigatePage(slug);
    return;
  }
  if (href.startsWith('https://') || href.startsWith('http://')) {
    Linking.openURL(href).catch(() => {});
  }
}

function renderInlineTokens(
  text: string,
  theme: ThemeColors,
  onNavigatePage: (slug: string) => void,
) {
  return parseInline(text).map((token, idx) => {
    switch (token.type) {
      case 'bold':
        return (
          <Text key={idx} style={styles.bold}>
            {token.text}
          </Text>
        );
      case 'italic':
        return (
          <Text key={idx} style={styles.italic}>
            {token.text}
          </Text>
        );
      case 'code':
        return (
          <Text
            key={idx}
            style={[
              styles.inlineCode,
              {backgroundColor: theme.codeBg, color: theme.text},
            ]}>
            {token.text}
          </Text>
        );
      case 'link':
        return (
          <Text
            key={idx}
            accessibilityRole="link"
            accessibilityLabel={token.label}
            style={[styles.link, {color: theme.primary}]}
            onPress={() => handleLinkPress(token.href, onNavigatePage)}>
            {token.label}
          </Text>
        );
      case 'text':
      default:
        return token.text;
    }
  });
}

function headingFontSize(level: number): number {
  switch (level) {
    case 1:
      return 24;
    case 2:
      return 20;
    case 3:
      return 18;
    default:
      return 16;
  }
}

/**
 * Renders raw Help Page Markdown natively with system font scaling,
 * light/dark mode support, screen-reader roles, in-app `<slug>.md`
 * navigation, and external `https://` link opening.
 */
export function MarkdownView({markdown, onNavigatePage}: MarkdownViewProps) {
  const theme = useThemeColors();
  const blocks = parseBlocks(markdown);

  return (
    <View style={styles.root}>
      {blocks.map((block, index) => {
        if (block.type === 'heading') {
          return (
            <Text
              key={index}
              accessibilityRole="header"
              allowFontScaling={true}
              style={[
                styles.heading,
                {
                  color: theme.text,
                  fontSize: headingFontSize(block.level),
                },
              ]}>
              {renderInlineTokens(block.text, theme, onNavigatePage)}
            </Text>
          );
        }

        if (block.type === 'code') {
          return (
            <ScrollView
              key={index}
              horizontal={true}
              style={[
                styles.codeBlock,
                {backgroundColor: theme.codeBg, borderColor: theme.border},
              ]}>
              <Text
                allowFontScaling={true}
                selectable={true}
                style={[styles.codeText, {color: theme.text}]}>
                {block.text}
              </Text>
            </ScrollView>
          );
        }

        if (block.type === 'list') {
          return (
            <View key={index} style={styles.list}>
              {block.items.map((item, itemIdx) => (
                <View key={itemIdx} style={styles.listItem}>
                  <Text
                    allowFontScaling={true}
                    style={[styles.listMarker, {color: theme.mutedText}]}>
                    {block.ordered ? `${itemIdx + 1}.` : '•'}
                  </Text>
                  <Text
                    allowFontScaling={true}
                    style={[styles.listText, {color: theme.text}]}>
                    {renderInlineTokens(item, theme, onNavigatePage)}
                  </Text>
                </View>
              ))}
            </View>
          );
        }

        return (
          <Text
            key={index}
            allowFontScaling={true}
            style={[styles.paragraph, {color: theme.text}]}>
            {renderInlineTokens(block.text, theme, onNavigatePage)}
          </Text>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    gap: 12,
  },
  heading: {
    fontWeight: '700',
    marginTop: 8,
    marginBottom: 4,
  },
  paragraph: {
    fontSize: 16,
    lineHeight: 24,
  },
  list: {
    gap: 6,
  },
  listItem: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    paddingLeft: 8,
  },
  listMarker: {
    fontSize: 16,
    lineHeight: 24,
    width: 22,
  },
  listText: {
    flex: 1,
    fontSize: 16,
    lineHeight: 24,
  },
  codeBlock: {
    borderWidth: 1,
    borderRadius: 8,
    padding: 12,
  },
  codeText: {
    fontFamily: MONOSPACE_FONT,
    fontSize: 14,
    lineHeight: 20,
  },
  bold: {
    fontWeight: '700',
  },
  italic: {
    fontStyle: 'italic',
  },
  inlineCode: {
    fontFamily: MONOSPACE_FONT,
    fontSize: 14,
  },
  link: {
    textDecorationLine: 'underline',
    fontWeight: '500',
  },
});
