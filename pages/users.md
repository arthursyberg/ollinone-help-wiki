---
title: Users
group: For Admins
order: 7
release: 0.1.1
---

# Users

Open **Users** in the Hub to invite household members, reset passwords, grant Admin access, or delete a User.

## Inviting a User

Choose **Invite someone** on the **Users** screen to create an invite link, and send it to the person joining your Hub. They choose their own username and password. Each link works once.

## Password resets

If a User forgets their password, open their menu on the **Users** screen and choose **Reset password**. Share the reset link with them so they can choose a new password. If they lost their authenticator app, choose **Clear two-factor sign-in**.

## Making an Admin

An **Admin** can install and remove Apps and reach all Admin screens in the Hub. To promote a User, open their menu on the **Users** screen and choose **Make Admin**; **Make a User, not an Admin** does the reverse. Every Hub must keep at least one Admin.

## User Deletion and its 24 hours

Choosing **Delete** in a User's menu starts **User Deletion**:

1. The User is signed out immediately and can no longer sign in.
2. You have 24 hours to choose **Undo** if it was a mistake.
3. After 24 hours, the Hub sends a **Notice** to every App to erase everything owned by that User. Items shared with other Users stay, credited to `deleted user`.

If an App is **Uninstalled** at the time, the Hub holds the Notice and sends it if the App is installed again. A restored backup never brings a deleted User back (see [Backups](backups.md)).
