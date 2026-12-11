---
title: Publish and update your App
group: For App Authors
order: 15
release: 2026.12.0
---

# Publish and update your App

Once you have built and tested your **App** (see [Make your first App](make-your-first-app.md) and [Test your App](test-your-app.md)), publish its **App Package** so **Admins** can install it from the **Shop**. For the publishing and versioning rules, see [`docs/app-package.md`](https://github.com/arthursyberg/OllinOne/blob/main/docs/app-package.md).

## 1. Publish to the Community Source

1. Build and push your container image to a public registry so any **Hub** can pull it without signing in.
2. Fill the image's `@sha256:...` digest into `package/ollinone.yaml` and run `ollinone-package-check`.
3. Submit your App Package to the **Community Source**. Automated checks verify the package before it appears in the **Shop** (marked as unreviewed).

## 2. Versioning and dataVersion

- Bump `version` in `package/ollinone.yaml` for each new release and verify with `ollinone-package-check -previous`.
- Keep `dataVersion` unchanged when your stored schema or file layout is backwards-compatible, and bump it according to [`docs/app-package.md`](https://github.com/arthursyberg/OllinOne/blob/main/docs/app-package.md) when a data migration is required.

## 3. Promotion to the Official Source

After an App is in the **Community Source**, the OllinOne team can review it by hand and promote it to the **Official Source**. Every subsequent version is reviewed again before it appears in the Official Source.
