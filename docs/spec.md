# Spec: Help Wiki 1.0 (App and Sister App)

Draft, 2026-12-10. Nothing has been built yet. Vocabulary follows OllinOne's [`GLOSSARY.md`](https://github.com/arthursyberg/OllinOne/blob/main/GLOSSARY.md). `docs/app-package.md` here always means [the guide in the OllinOne repo](https://github.com/arthursyberg/OllinOne/blob/main/docs/app-package.md).

## Decisions made

| Question | Decision |
|---|---|
| First pages | For Users, for Admins and for App Authors |
| Editing | Read-only. Pages ship inside the App, which stores nothing about anyone |
| Sister App | For iPhone and Android, from one React Native codebase. Changed 2026-12-11: 1.0.0 is for browsers only, and the manifest declares the Sister App in an update once both stores list it |
| Phone sign-in | The QR code only sets up the Hub's address. The User then signs in as usual, with password and two-factor code. **Needs a [change to the Hub](#the-hub-change-this-needs) first** |
| Staying signed in | No one-hour limit. A User stays signed in as long as they open the App at least once every 30 days |
| Repo | `arthursyberg/ollinone-help-wiki`, public from the start |
| License | MIT |
| App id | `fyi.ollinone.helpwiki` (can never change) |

The rest are under [Smaller choices](#smaller-choices).

## Problem

A household with a Hub has nowhere to look things up. The Hub's screens explain themselves one at a time, but nothing explains the Recovery Kit, Restrictions, backups or what to do when the Tunnel is down. That last one is the hardest: when the Tunnel is down the Hub cannot be reached, so help kept only inside the Hub is missing exactly when an Admin needs it.

App Authors have a complete reference in `docs/app-package.md`, but no step-by-step guide and no finished App to copy. The only working example is a test fixture full of routes made for tests.

## Solution

The Help Wiki is a First-party App that serves a small set of plain-language pages to every User of a Hub, at `https://help.<the Admin's domain>`. Users arrive already signed in. The pages are part of the App's image, so they change only when an Admin updates the App.

Its Sister App is set up by scanning a QR code, signs the User in at the Hub, shows the same pages, and keeps a copy on the phone. The help stays readable when the Hub, the Tunnel or the internet is down. Anyone can also read the pages on GitHub, because they are plain Markdown in a public repo.

The App is kept as small as possible so that it doubles as the example for App Authors: one image, no database, no file storage, no settings. The repo is laid out to be read, and the App Author pages walk through it.

## User stories

### Users

1. As a User, I want to open the Help Wiki from my home screen already signed in, so that help is one tap away.
2. As a User, I want pages grouped by who they are for, so that I don't wade through Admin topics.
3. As a User, I want to learn how to change my password, turn on two-factor sign-in and sign out a browser I no longer use, so that my account is safe.
4. As a User, I want to know why an App I heard about isn't on my home screen, so that I know to ask an Admin.
5. As a User, I want pages that read well on a phone and with a screen reader, so that I can use them on any device.
6. As a User, I want a link to a help page to open that page after I sign in, so that people can send me the right one.

### Admins

7. As an Admin, I want to know what the Recovery Kit is for and where to keep it, so that I can recover my Hub.
8. As an Admin, I want each restrictive or destructive action explained (Restriction, Uninstall, Purge, User Deletion), so that I know what it does before I do it.
9. As an Admin, I want the steps for Tunnel Repair and Hub Restore on my phone, so that I can follow them while the Hub is unreachable.
10. As an Admin, I want each page to name the Release it was checked against, so that I can tell if it may be out of date.

### Sister App

11. As a User, I want to scan a QR code that fills in my Hub's address, so that I don't have to type it.
12. As a User, I want to sign in on my phone with my usual password and two-factor code, so that it works like signing in anywhere else.
13. As a User, I want to stay signed in, so that I'm not asked again while I keep using the App.
14. As a User, I want the pages to open without a connection, so that help works when the Hub doesn't.
15. As a User, I want to sign out in the phone app, so that the Hub no longer lists my phone.
16. As a User whose phone was disconnected, I want the app to say so and offer to connect again, so that I'm not left with an error.

### App Authors

17. As an App Author, I want a guide that takes me from an empty folder to an App running on a Hub, so that I don't have to piece it together from a reference.
18. As an App Author, I want a small finished App under a license that lets me copy it, so that I can start from something that works.
19. As an App Author, I want to see the notice endpoint and phone sign-in done properly, so that I get the security checks right.

## First pages

Fifteen short pages. Each answers one question, uses the Hub's own screen names, and ends with the Release it was checked against. Text only in this version: screenshots go stale first.

| Group | Page | Covers |
|---|---|---|
| For everyone | Signing in | Password, two-factor codes, forgotten password |
| | Your Apps | Opening Apps; why one may be missing (Restrictions) |
| | Your security | Change password, two-factor sign-in, where you are signed in |
| | Connecting a phone | Scanning the code, signing in, disconnecting a phone |
| For Admins | The Shop | Installing; Official Source and Community Source |
| | Looking after Apps | Updates, rolling back, logs, Uninstall, Purge |
| | Users | Invites, password resets, making an Admin, User Deletion and its 24 hours |
| | Restrictions | Who can open an App |
| | Backups | Nightly backups, Backup Destinations, Test Restore, restoring an App |
| | The Recovery Kit | What each key is for, where to keep it |
| | The Tunnel | What it does, changing the token or the domain |
| | When something breaks | Alerts, Tunnel Repair, Hub Restore, the Repair Key |
| For App Authors | Make your first App | A walk through this repo: manifest, image, sign-in, notices |
| | Test your App | The checker, then a real Hub |
| | Publish and update your App | The Community Source, versions, data version, promotion |

- The App Author pages teach by steps and link to `docs/app-package.md` for the rules. They never restate a rule, so each has one home.
- The Help Wiki stores no data, so it cannot show how to erase any. "Make your first App" covers erasing with its own short example, and links to the fixture App's [`notices.go`](https://github.com/arthursyberg/OllinOne/blob/main/test/fixtures/apps/notes/notices.go).

## What the App Package declares

This manifest was run through `ollinone-package-check` on 2026-12-10 and passes. The image digest and App Store number are placeholders.

```yaml
id: fyi.ollinone.helpwiki
name: Help Wiki
version: 1.0.0
license: MIT
author: OllinOne
description: OllinOne's own help, for everyone on your Hub and for anyone making an App.
icon: icon.png
screenshots:
  - screenshots/contents.png
category: help
dataVersion: 1

images:
  - name: web
    image: ghcr.io/arthursyberg/ollinone-help-wiki@sha256:<digest>
    web: true

web:
  address: help
  port: 8080
  healthCheck: /healthz

needs:
  secrets:
    - name: session-key

oidc:
  redirectPaths:
    - /auth/callback

notices:
  endpoint: /ollinone/notices

sisterApp:
  id: fyi.ollinone.helpwiki.mobile
  stores:
    appStore: https://apps.apple.com/app/id<number>
    playStore: https://play.google.com/store/apps/details?id=fyi.ollinone.helpwiki.mobile
```

- **No databases, storage or settings.** The one secret signs the session cookie.
- **`dataVersion` is still required**, and stays 1 until the App stores something.
- **`web.address` should not change after 1.0.** It would break links, and phones that are already set up.
- **`sisterApp.id` becomes part of phone sign-in** after the [Hub change](#the-hub-change-this-needs).

## The App

One Go program with the pages built in, in a `FROM scratch` image that runs as user 65534 and listens on 8080. It uses the same sign-in library as the fixture App, `zitadel/oidc`. Pages are Markdown files, turned into HTML by the server. The web pages need no JavaScript.

| Route | Who may call it | Answer |
|---|---|---|
| `GET /` and `GET /<page>` | A signed-in User | The contents, or a page |
| `GET /login` | Anyone | Starts signing in at the Hub |
| `GET /auth/callback` | Anyone | Finishes signing in |
| `POST /logout` | A signed-in User | Signs out of the App |
| `GET /phone/pages` | The Sister App | Every page, as JSON |
| `POST /ollinone/notices` | The Hub | Acknowledges a notice |
| `GET /healthz` | Anyone | `200` once the server is up |

The Hub does not check sign-in before passing a request on, and every route can be reached from the internet through the Tunnel. So the App refuses everything by default, and only the routes marked "Anyone" answer without a check.

### Signing Users in

1. A request without a valid session is sent to `/login`, which remembers the page asked for.
2. The App uses the authorization code flow with PKCE (`S256`) and the scopes `openid profile offline_access`. It discovers the issuer from `OLLINONE_OIDC_DISCOVERY_URL` at the first sign-in, not at start, so it can pass its health check without the Hub.
3. The User signs in on the Hub's own page, with password and two-factor code. If they are already signed in to the Hub, they go straight through.
4. After the callback the App sets its own session cookie and returns the User to the page they asked for. It only returns to a path on its own address.

**Staying signed in.** The User is never signed out on a timer while they keep using the App. The cookie holds the User's subject and the refresh token the Hub issued, encrypted with a key derived from `OLLINONE_SECRET_SESSION_KEY`. It is `__Host-` prefixed, `Secure`, `HttpOnly` and `SameSite=Lax`, so the server still stores nothing.

The Hub's access tokens last 15 minutes. When one has run out, the App renews it in the background while answering the next page, and the User sees nothing. Each renewal starts the 30 days again.

**Cutting someone off.** The Hub refuses to renew for a User who was deleted or restricted out, so they lose the App within 15 minutes. The App then sends the browser to the Hub's sign-in page, which refuses them too.

**Two tabs at once.** A refresh token works once, so two tabs renewing together leave one refused. That tab goes through the Hub's sign-in and comes straight back if the User is still signed in there.

**Signing out.** "Sign out" revokes the refresh token and clears the cookie. A User still signed in to the Hub goes straight back in at the next visit, and the page says so. Signing out of the Hub does not sign them out of the App.

### Answering the User Deletion notice

At `POST /ollinone/notices` the App:

1. reads the body, up to 64 KB;
2. checks the `OllinOne-Signature` header against the exact body with `OLLINONE_NOTICE_KEY`, and answers `401` if it doesn't match;
3. checks that `app` is its own id (`OLLINONE_OIDC_CLIENT_ID`), and answers `400` if not;
4. answers `204`.

It has nothing to erase: the server stores nothing about any User, and the Hub has already stopped renewing their session. The same answer is right for a repeated notice and for a notice `type` it doesn't know. The checks still matter, because App Authors will copy this code. A comment marks where an App with data erases it.

## The Sister App

One React Native codebase for iPhone and Android, in the same repo. It has five screens: set up, sign in, contents, page, and settings with sign out.

**Setting up.** The User opens "Connect phone" in the Hub and scans the QR code from inside the app. The code holds the Hub's address and the App's id. It holds nothing secret, doesn't run out, and works for anyone in the household. The app checks that the id is `fyi.ollinone.helpwiki`. A User without a second screen can type the Hub's address instead.

**Signing in.** The app opens the Hub's own sign-in page in the phone's browser sheet. The User types their password and two-factor code there, and the Hub sends them back to the app signed in. The app never sees the password, so a Sister App still has no login of its own. The Hub tells the app where the Help Wiki is when the sign-in finishes. The sign-in uses the authorization code flow with PKCE.

**Fetching pages.** The app gets an access token with its refresh token, then calls `GET /phone/pages`. The App checks the token at the Hub's introspection endpoint on every call. It accepts only a live token whose `client_id` is `phone:fyi.ollinone.helpwiki`. The app fetches whenever it opens and only replaces its copy once the new one has fully arrived.

**Without a connection.** The saved pages open as usual, with the date they were saved. Pages hold no personal data, so they stay on the phone after signing out or being disconnected.

**Keeping the sign-in.** The refresh token is kept in the phone's secure storage and replaced at every use. The User stays signed in as long as they open the app at least once every 30 days. If the Hub refuses the token, the app asks them to sign in again and keeps the pages. That happens when:

- the phone was disconnected, or the User was deleted or restricted out;
- the phone went unused for 30 days;
- the Hub replaced the token but its answer never arrived.

If an Admin moves the Hub to another domain, the User scans the new code and signs in again.

**Signing out.** The app revokes its refresh token, which removes the phone from the Hub's list, then forgets its tokens. It keeps the Hub's address, so signing back in needs no new scan.

**Privacy.** The app talks only to the User's Hub. No analytics, crash reporting or tracking.

### The Hub change this needs

The Hub can't do this today. Its QR code is itself the sign-in: it works once, for five minutes, and signs the phone in as whoever showed it, with no password. A Sister App isn't allowed to use the Hub's sign-in page at all.

The change affects every Sister App, so it belongs in the OllinOne repo and has its own spec: [arthursyberg/OllinOne#75](https://github.com/arthursyberg/OllinOne/issues/75).

What it costs: the User types a password on their phone once. What it gains: a photo of the QR code no longer signs anyone in, the Hub tells the phone where the App is, and store reviewers can sign in like any User.

### Getting into the stores

This is the slowest part of the first version, and most of it needs the maintainer in person:

- A paid Apple developer account, and a Google Play developer account. Google may ask a new personal account for a closed test period first; check the current rules before planning a date.
- A demo Hub that stays up during review, with a User for the reviewers, who type its address and sign in.
- The App must be installed on that demo Hub before it is in either Source. The demo Hub therefore uses a Source of its own.
- A privacy policy at a public address. `ollinone.fyi` would suit.

## Repo layout

```
README.md        what this is, and where an App Author starts reading
pages/           the help pages, in Markdown
main.go …        the App
Dockerfile
package/         the App Package: ollinone.yaml, icon, screenshots
phone/           the Sister App
test/            tests against a real Hub
```

`package/ollinone.yaml` holds `{{IMAGE}}` where the digest goes, as the fixture App's does. The release workflow builds the image for `linux/amd64`, pushes it to GitHub's registry, fills in its digest, runs the checker on the result, and attaches the finished App Package to the release. The registry package must be set to public once by hand, or Hubs cannot download it.

## Testing

A good test looks only at what a User, an Admin, a phone or the Hub could see.

### 1. The App Package

On every change, CI fills in a digest and runs the checker. No clone of OllinOne is needed:

```sh
go run github.com/arthursyberg/OllinOne/cmd/ollinone-package-check@<pinned commit> package
```

From 1.0.1 on it also runs with `-previous` against the last published package. The checker does not download the image or open the store links, so it passes with placeholders. The release workflow checks those itself: the image downloads without signing in, and both store links answer.

### 2. The pages

Every page is in the contents, every link between pages works, and every page names a Release. An accessibility check covers the contents and one page, in light and dark.

### 3. A real Hub, in CI

The tests use OllinOne's own harness (`test/integration/harness`), which starts a real Hub in Docker with stand-ins for Cloudflare. The harness only builds Apps from OllinOne's own folder, so the Help Wiki's tests check out OllinOne at a pinned commit, point Go at that copy, push their image to a throwaway registry, and write their own Source for `WithCommunitySource`. This needs Linux.

1. The App installs and passes its health check.
2. A signed-in User opens a page and lands on it without typing anything. A signed-out one signs in first and then lands on the same page.
3. Without a session, every page and `/phone/pages` refuse to show content.
4. A `return to` address outside the App is ignored.
5. A User restricted out of the App cannot sign in to it. One already signed in loses it once their access token runs out.
6. After a User Deletion (with the 24 hours shortened by `OLLINONE_USER_DELETION_GRACE`), the Hub lists the Help Wiki as confirmed.
7. A notice with a bad signature, or for another App, is refused. A repeated one is accepted.
8. A scripted stand-in for the phone reads the QR code, signs in at the Hub with a password and two-factor code, fetches the pages, refreshes, and is refused once disconnected. The App's own access token is refused at `/phone/pages`.
9. A User stays signed in after their access token runs out, with no trip through the Hub, and is signed out by "Sign out".
10. Moving the Hub to another domain leaves the App working at its new address.
11. Uninstalling and installing again works, as does updating from the previous version.

### 4. The Sister App

Automated tests cover reading the QR code, typing an address, coming back from the Hub's sign-in page, replacing the refresh token, each refusal message, and opening saved pages offline.

### 5. A real Hub, by hand, before each release

On a Hub with a real Tunnel, with `OLLINONE_COMMUNITY_SOURCE` set to a test Source:

- Install from the Shop, open every page on a computer and on a phone.
- Set up and sign in on a real iPhone and a real Android phone, with two-factor sign-in on. Turn the Tunnel off and read "When something breaks" on both.
- Disconnect each phone from the Hub and check what it says.
- Delete a test User and check that the Hub shows the Help Wiki as confirmed.

## Order of work

1. The App and its pages, for browsers only.
2. The [Hub change](#the-hub-change-this-needs), in the OllinOne repo. It can run alongside step 1, and Hubs need a Release that includes it.
3. The Sister App, tested on real phones.
4. The demo Hub, then review by both stores.
5. The App Package, with working store links, goes to the Community Source.
6. Hand review and promotion to the Official Source.

Step 3 waits for step 2. Step 5 waits on both stores, because the manifest names both links. It also needs the Community Source to accept submissions: today that repo holds only a README and an empty `apps/` folder, with no automated check.

## Out of scope

- Editing pages in the Hub, household notes, bookmarks and "was this helpful" counts. Letting only Admins edit would first need the Hub to tell Apps who is an Admin, which it doesn't today.
- Search. Fifteen pages fit in one list of contents.
- Pictures, video and languages other than English.
- Other changes to the Hub: help links on its screens, or installing the Help Wiki by default. An Admin installs it from the Shop like any other App.
- Push notifications, tablet layouts and any store besides Apple's and Google's.
- The Sources' own checks and review process, and fixes to `docs/app-package.md`.

## Smaller choices

Settled on 2026-12-10:

1. **Address:** `help`, so the App is at `https://help.<domain>`. Hard to change after 1.0.
2. **Sister App id:** `fyi.ollinone.helpwiki.mobile`, used in both stores. Can never change once listed.
3. **One repo** for the App, the pages and the Sister App. Issue #5 can be read as giving the Sister App its own.
4. **Saved pages stay on the phone** after signing out.
5. **Go** for the App, to match the Hub and the fixture App.
