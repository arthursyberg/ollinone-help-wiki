---
title: When something breaks
group: For Admins
order: 12
release: 0.1.1
---

# When something breaks

This page covers how to read **Alerts**, fix a broken **Tunnel** while the Hub is unreachable, and recover from a failed machine.

The Help Wiki runs on your Hub, so you cannot open it while the Hub is unreachable. Print this page now and keep it with [The Recovery Kit](the-recovery-kit.md).

## Alerts

Open **Alerts** in the Hub to see active problems—such as an App failing its health check, a nearly full disk, or a failed **Test Restore**. Alerts stay on the **Alerts** screen until the problem is resolved. The Hub sends no email.

For an App Alert, check the App's **Logs** or try **Roll back** (see [Looking after Apps](looking-after-apps.md)).

## Tunnel Repair

If [The Tunnel](the-tunnel.md) goes down and nobody can reach the Hub at your domain:

1. Connect a device to your **Home Network** (the Hub's own address only answers on your Home Network, never through the Tunnel).
2. Open the Core's local address in a browser to reach the **Tunnel Repair** page.
3. Enter the recovery code from [The Recovery Kit](the-recovery-kit.md) and paste a working Tunnel token from Cloudflare.

## Hub Restore

If the machine running your Core dies:

1. Install OllinOne **Core** from a thumbstick onto a replacement machine.
2. Complete the **Tunnel** step of first-run setup from your **Home Network**.
3. Choose **Hub Restore** instead of creating a new Admin, and enter the backup encryption key from [The Recovery Kit](the-recovery-kit.md) along with your **Backup Destination** (see [Backups](backups.md)).

Your Users, settings, installed Apps with their **App Data**, and kept App Data from **Uninstalled** Apps all come back. Every App erases deleted Users again, and the restored Hub keeps the Tunnel you just set up.

## The Repair Key

A **Repair Key** is an SSH key that lets an Admin log in to the Core as its superuser from the **Home Network** only to repair the machine by hand. You can set or remove the Repair Key during first-run setup or in the Hub's settings. Without a Repair Key, nobody can log in over SSH, and password login is never allowed.
