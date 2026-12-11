---
title: Backups
group: For Admins
order: 9
release: 0.1.1
---

# Backups

Your Hub backs up your **App Data**, settings, and **Users** every night. Open **Backups** in the Hub to manage where backups are stored and to restore an App.

## Backup Destinations

A Hub always keeps backups on its own disk. On the **Backups** screen, you can also add up to one external drive or network share and one S3-compatible bucket you own.

Each **Backup Destination** holds a complete, encrypted copy of your backups using the backup encryption key from [The Recovery Kit](the-recovery-kit.md). Every destination is tested before the Hub saves it.

## Test Restore

Every week, the Hub runs a **Test Restore**: it checks each Backup Destination's integrity, restores a sampled App's App Data from its latest backup into a scratch area, and verifies it without touching the live App. If a Test Restore fails, the Hub raises an **Alert** (see [When something breaks](when-something-breaks.md)).

## Restoring an App

To put one App back as it was, open **Backups**, pick a backup under **Backups on the Hub's disk**, choose the App and select **Restore this App**. Restoring a backup never brings back a User removed by **User Deletion** (see [Users](users.md)).

If the whole machine fails and you need to restore onto a fresh **Core**, see **Hub Restore** in [When something breaks](when-something-breaks.md).
