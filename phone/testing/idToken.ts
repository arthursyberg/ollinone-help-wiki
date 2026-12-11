// Jest runs on Node; the app's own types leave its globals out.
declare const Buffer: {
  from(text: string): {toString(encoding: 'base64url'): string};
};

/**
 * An ID token as the Hub gives a phone, saying where the App is. Its name
 * claim is not ASCII, as a User's may be.
 */
export function idTokenWith(claims: Record<string, unknown>): string {
  const part = (value: unknown) =>
    Buffer.from(JSON.stringify(value)).toString('base64url');
  return `${part({alg: 'RS256'})}.${part({name: 'Zoë', ...claims})}.signature`;
}
