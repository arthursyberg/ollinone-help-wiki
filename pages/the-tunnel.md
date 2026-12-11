---
title: The Tunnel
group: For Admins
order: 11
release: 2026.12.0
---

# The Tunnel

Every device reaches your Hub and every App—both at home and away—through a Cloudflare **Tunnel** in your own Cloudflare account, at your own domain.

## What it does

The Tunnel routes traffic from your domain (for example, `https://help.<your-domain>`) to your Hub without opening ports on your home router. Because all traffic passes through the Tunnel, your Hub cannot be reached when your internet connection or the Tunnel is down. Cloudflare can see the traffic that passes through it.

## Changing the token or the domain

Open **Tunnel** in the Hub's settings to:

- **Change the Tunnel token**: Paste a new token from your Cloudflare dashboard if you rotate or recreate the Tunnel.
- **Move to another domain**: Update the Tunnel and domain settings so your Hub and Apps move to the new domain.

If you moved your Hub to a new domain, **Sister Apps** will need to scan the new QR code on **Connect phone** and sign in again (see [Connecting a phone](connecting-a-phone.md)).

If the Tunnel is already down and you cannot reach the Hub, use **Tunnel Repair** (see [When something breaks](when-something-breaks.md)).
