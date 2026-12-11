---
title: Looking after Apps
group: For Admins
order: 6
release: 0.1.1
---

# Looking after Apps

Open **Apps** in the Hub and select an App to update it, roll it back, read its logs, or remove it.

## Updates and rolling back

When a newer version of an App is available in its **Source**, the Hub offers to update it, and backs the App up first. Nothing updates until an Admin approves it. If an update misbehaves, choose **Roll back** on the App's screen. This also puts the App's data back as it was just before the update.

## Logs

**Logs** on an App's screen shows the last 200 lines the App wrote. Logs stay on your Hub and are useful when an App fails its health check or raises an **Alert** (see [When something breaks](when-something-breaks.md)).

## Uninstall and Purge

- **Uninstall** stops and removes the App, but keeps its **App Data** (its databases, files, and any [Restrictions](restrictions.md)) on your Hub. Installing the same App again from [The Shop](the-shop.md) picks its App Data back up.
- **Purge** permanently destroys the App's **App Data**, either at the same time as an Uninstall or later for an App whose data was kept. A Purge cannot be undone unless you restore from [Backups](backups.md).

## Updates to OllinOne itself

The Core installs new versions of OllinOne by itself between 02:00 and 02:45 at night, so there is no button to press. If the Hub does not start properly with a new version, the Core goes back to the one before. **Updates** in the Hub's settings shows the version your Hub runs and how past updates went.
