import React from 'react';
import {Linking, useColorScheme} from 'react-native';
import {fireEvent, render, screen} from '@testing-library/react-native';
import {MarkdownView} from '../src/components/MarkdownView';

jest.mock('react-native/Libraries/Utilities/useColorScheme', () => ({
  __esModule: true,
  default: jest.fn(() => 'light'),
}));

describe('MarkdownView native renderer', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    (useColorScheme as jest.Mock).mockReturnValue('light');
  });

  it('renders headings, paragraphs, lists, code blocks, and inline formatting natively with font scaling and accessibility roles', async () => {
    const markdown = [
      '# Signing in',
      '',
      'Use your **password** and `six-digit` code.',
      '',
      '## Steps',
      '',
      '- Open the Hub',
      '- Enter your code',
      '',
      '1. First step',
      '2. Second step',
      '',
      '```go',
      'fmt.Println("ok")',
      '```',
    ].join('\n');

    await render(
      <MarkdownView markdown={markdown} onNavigatePage={jest.fn()} />,
    );

    const headers = screen.getAllByRole('header');
    expect(headers).toHaveLength(2);
    expect(headers[0].props.allowFontScaling).toBe(true);
    expect(screen.getByText('Signing in')).toBeTruthy();
    expect(screen.getByText('Steps')).toBeTruthy();
    expect(screen.getByText(/Open the Hub/)).toBeTruthy();
    expect(screen.getByText(/First step/)).toBeTruthy();
    expect(screen.getByText('fmt.Println("ok")')).toBeTruthy();
  });

  it('navigates in-app for <slug>.md links and opens https:// links with Linking.openURL', async () => {
    const onNavigatePage = jest.fn();
    const openUrlSpy = jest
      .spyOn(Linking, 'openURL')
      .mockResolvedValueOnce(undefined as never);

    const markdown = [
      'See [Your security](your-security.md) for details.',
      '',
      'Read [App docs](https://github.com/arthursyberg/OllinOne) online.',
    ].join('\n');

    await render(
      <MarkdownView markdown={markdown} onNavigatePage={onNavigatePage} />,
    );

    await fireEvent.press(screen.getByRole('link', {name: 'Your security'}));
    expect(onNavigatePage).toHaveBeenCalledWith('your-security');
    expect(openUrlSpy).not.toHaveBeenCalled();

    await fireEvent.press(screen.getByRole('link', {name: 'App docs'}));
    expect(openUrlSpy).toHaveBeenCalledWith(
      'https://github.com/arthursyberg/OllinOne',
    );
  });

  it('adapts colors for dark mode', async () => {
    (useColorScheme as jest.Mock).mockReturnValue('dark');
    await render(
      <MarkdownView
        markdown={'# Dark heading\n\nBody text.'}
        onNavigatePage={jest.fn()}
      />,
    );

    const heading = screen.getByRole('header', {name: 'Dark heading'});
    const flattened = Array.isArray(heading.props.style)
      ? Object.assign({}, ...heading.props.style)
      : heading.props.style;
    expect(flattened.color).toBe('#f5f5f5');
  });
});
