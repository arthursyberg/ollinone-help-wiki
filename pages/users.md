---
title: Users
group: For Admins
order: 7
release: 2026.12.0
---

# Users

Open **Users** in the Hub to invite household members, reset passwords, grant Admin access, or delete a User.

## Inviting a User

Select **Invite User** on the **Users** screen to create an invite link. Send the link to the person joining your Hub so they can set their password and two-factor authenticator app (see [Signing in](signing-in.md)).

## Password resets

If a User forgets their password, select them on the **Users** screen and choose **Reset password**. Share the reset link with them so they can choose a new password.

## Making an Admin

An **Admin** can install and remove Apps and reach all Admin screens in the Hub. To promote or demote a User, open their entry on the **Users** screen and change their Admin setting. Every Hub must keep at least one Admin.

## User Deletion and its 24 hours

Choosing **Delete User** starts **User Deletion**:

1. The User is signed out immediately and can no longer sign in.
2. You have 24 hours to cancel User Deletion if it was a mistake.
3. After 24 hours, the Hub sends a **Notice** to every App to erase everything owned by that User. Items shared with other Users stay, credited to `deleted user`.

If an App is **Uninstalled** at the time, the Hub holds the Notice and sends it if the App is installed again. A restored backup never brings a deleted User back (see [Backups](backups.md)).
