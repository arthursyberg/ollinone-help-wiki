---
title: Test your App
group: For App Authors
order: 14
release: 2026.12.0
---

# Test your App

Before publishing an **App**, verify its **App Package** with the checker and then run it against a real **Hub**. For all package rules, see [`docs/app-package.md`](https://github.com/arthursyberg/OllinOne/blob/main/docs/app-package.md).

## 1. Run the package checker

Replace `{{IMAGE}}` in `package/ollinone.yaml` with a valid digest, then run `ollinone-package-check` against your `package/` folder:

```sh
go run github.com/arthursyberg/OllinOne/cmd/ollinone-package-check@main package
```

When testing an update to an already published App, pass `-previous` pointing to the previous package so upgrade checks run too.

## 2. Test on a real Hub

The checker validates the manifest and assets, not your running container. Next, test your App end-to-end against a real Hub using OllinOne's integration harness (`test/integration/harness` in the OllinOne repository) or a test Hub:

1. Install the App and confirm its health check passes.
2. Check that signed-out requests to protected routes are refused, and signed-in Users land on the requested page.
3. Verify that **Restrictions** block excluded Users and that **User Deletion** notices reject bad signatures and erase User data.
4. Test **Uninstall**, reinstalling with kept **App Data**, and updating from the previous version.

When your tests pass, see [Publish and update your App](publish-and-update-your-app.md).
