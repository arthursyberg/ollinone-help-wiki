---
title: The Recovery Kit
group: For Admins
order: 10
release: 0.1.1
---

# The Recovery Kit

During first-run setup, your Hub generates a **Recovery Kit**—a set of emergency keys to print and keep outside the Hub. Without it, backups of **App Data** cannot be restored and **Tunnel Repair** cannot run.

## What each key is for

- **Recovery code**: Signs an **Admin** in who lost their authenticator app, and unlocks **Tunnel Repair** on your **Home Network** when the **Tunnel** is down (see [When something breaks](when-something-breaks.md)).
- **Backup encryption key**: Decrypts backups stored on your **Backup Destinations** during a **Hub Restore** (see [Backups](backups.md)).
- **Disk recovery key**: Unlocks the Core's encrypted disk if the machine cannot unlock it automatically at boot.

## Where to keep it

Print the Recovery Kit or store it in a secure place outside the Hub itself—for example, in a password manager you can reach without the Hub, and on paper in a safe place at home. Never store the only copy inside an App on the Hub.
