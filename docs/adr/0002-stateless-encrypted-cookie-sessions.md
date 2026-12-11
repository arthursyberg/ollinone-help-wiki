# Stateless encrypted-cookie sessions

The Go **App** stores no session data on the server—no database, no Redis, and no in-memory session map—and instead holds the **User**'s `subject`, `refresh_token`, and 15-minute `expires_at` timestamp inside an encrypted `__Host-` cookie derived from `OLLINONE_SECRET_SESSION_KEY`. This keeps the **App** as small and stateless as possible for **App Authors** copying it, and avoids any **User** data erasure logic beyond signature verification on `POST /ollinone/notices`.

## Consequences

- Because OIDC refresh tokens are single-use, two browser tabs renewing at the exact same moment after the 15-minute window expires will race; the losing tab falls back to the **Hub**'s sign-in flow and returns automatically if the **User** is still signed in there.
- Signing out of the **Hub** does not immediately clear the **App**'s cookie; access stops within 15 minutes when the next refresh fails.
