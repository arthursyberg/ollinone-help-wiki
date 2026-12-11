# QR discovery with standard OIDC and PKCE

The **Sister App**'s QR code carries only the **Hub**'s address and the **App**'s ID (`fyi.ollinone.helpwiki`), and the **User** signs in via standard OIDC authorization code flow with PKCE in the phone's system browser sheet—rather than scanning a one-time login QR token. A photo of the QR code can no longer sign anyone in, store reviewers can test the app by typing a demo **Hub** address and signing in normally, and the **Sister App** never handles passwords or two-factor codes directly.

## Consequences

- Requires [arthursyberg/OllinOne#75](https://github.com/arthursyberg/OllinOne/issues/75) in the **Hub** before **Sister App** sign-in can be tested end-to-end.
- **Users** type their password and two-factor code on their phone once, then stay signed in as long as they open the **Sister App** at least once every 30 days.
