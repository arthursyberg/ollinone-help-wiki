---
title: Looking after Apps
group: For Admins
order: 6
release: 2026.12.0
---

# Looking after Apps

Open **Apps** in the Hub and select an App to update it, roll it back, read its logs, or remove it.

## Updates and rolling back

When a newer version of an App is available in its **Source**, the Hub offers **Update**. If an update misbehaves, choose **Roll back** to return to the previous version.

## Logs

Select **Logs** on an App's screen to read its recent output. Logs stay on your Hub and are useful when an App fails its health check or raises an **Alert** (see [When something breaks](when-something-breaks.md)).

## Uninstall and Purge

- **Uninstall** stops and removes the App, but keeps its **App Data** (its databases, files, and any [Restrictions](restrictions.md)) on your Hub. Installing the same App again from [The Shop](the-shop.md) picks its App Data back up.
- **Purge** permanently destroys the App's **App Data**, either at the same time as an Uninstall or later for an App whose data was kept. A Purge cannot be undone unless you restore from [Backups](backups.md).
