# Pre-Release Verification Checklist

Run this manual check before tagging a release. It requires a real **Hub** with a real **Tunnel**, and a test **Source**. Sections 2 to 4 also need a real iPhone and a real Android device: skip them until the version that adds the **Sister App** to the manifest.

## Prerequisites

- [ ] **Hub** is running with a live **Tunnel** and `OLLINONE_COMMUNITY_SOURCE` set to a test **Source** containing the candidate **App Package**.
- [ ] For the first release (`v1.0.0`), ensure `ghcr.io/arthursyberg/ollinone-help-wiki` is set to **Public** so **Hubs** (and the release workflow's unauthenticated pull check) can download the image.

## 1. Install and Read Every Help Page

- [ ] Install **Help Wiki** from the **Hub** Shop using the test **Source**.
- [ ] Open the **App** on a desktop browser and read every **Help Page** (confirm contents, links, and **Checked Release** footer).
- [ ] Open the **App** on a mobile browser and read every **Help Page**.

## 2. Sister App Sign-In with 2FA (iPhone & Android)

- [ ] Install the **Sister App** (`fyi.ollinone.helpwiki.mobile`) on a real iPhone and a real Android device.
- [ ] Connect each device to the **Hub** and sign in as a **User** with two-factor authentication enabled.
- [ ] Confirm both devices sync the **Saved Copy** of all 15 **Help Pages**.

## 3. Offline Reading with Tunnel Off

- [ ] Turn off the **Tunnel** on the **Hub**.
- [ ] Open **"When something breaks"** from the **Saved Copy** on both the iPhone and Android devices and confirm it is readable offline.
- [ ] Turn the **Tunnel** back on.

## 4. Disconnecting Phones

- [ ] Disconnect each phone from the **Hub**.
- [ ] Trigger a refresh in the **Sister App** on both devices and confirm each shows the expected disconnection/refusal message while keeping the **Saved Copy** readable.

## 5. User Deletion

- [ ] Perform **User Deletion** for a test **User** on the **Hub**.
- [ ] Confirm the **Hub** reports **Help Wiki** as confirmed for that **User Deletion**.
