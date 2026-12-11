---
title: Make your first App
group: For App Authors
order: 13
release: 2026.12.0
---

# Make your first App

This repository is a complete, minimal **App** you can copy and adapt. Follow these steps to go from an empty folder to a working **App Package**. For the full rules on every field and endpoint, see [`docs/app-package.md`](https://github.com/arthursyberg/OllinOne/blob/main/docs/app-package.md).

## 1. Write the manifest

Start from `package/ollinone.yaml` in this repository. It declares your App's ID, address, health check path, container image digest placeholder (`{{IMAGE}}`), required secrets, OIDC redirect path, and **Notice** endpoint.

## 2. Build a small container image

Look at `Dockerfile` in this repository: a single static binary in a `FROM scratch` image running as non-root user `65534`, listening on the port declared in `package/ollinone.yaml`, and answering `GET /healthz` with `200`.

## 3. Sign Users in

The **Hub** does not check sign-in before forwarding requests to your App. Refuse every protected route unless the User has a valid session, and use OIDC authorization code flow with PKCE against `OLLINONE_OIDC_DISCOVERY_URL` (discovered on first sign-in so `/healthz` passes without the Hub).

## 4. Handle User Deletion notices

Every App must listen on its declared Notice endpoint (`POST /ollinone/notices`), verify the `OllinOne-Signature` header against `OLLINONE_NOTICE_KEY`, check that `app` matches `OLLINONE_OIDC_CLIENT_ID`, and acknowledge with `204`.

Because the Help Wiki stores no User data, here is a short example of erasing a deleted User's rows in PostgreSQL before returning `204`:

```go
err = pgx.BeginFunc(r.Context(), db, func(tx pgx.Tx) error {
	if _, err := tx.Exec(r.Context(),
		`DELETE FROM items WHERE owner = $1 AND NOT shared`, n.Subject); err != nil {
		return err
	}
	_, err := tx.Exec(r.Context(),
		`UPDATE items SET owner = 'deleted user' WHERE owner = $1`, n.Subject)
	return err
})
```

For the full working handler, see the fixture App's [`notices.go`](https://github.com/arthursyberg/OllinOne/blob/main/test/fixtures/apps/notes/notices.go).

Next, see [Test your App](test-your-app.md).
