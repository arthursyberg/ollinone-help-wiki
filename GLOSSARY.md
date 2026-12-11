# Help Wiki

OllinOne's built-in help **App** and offline-capable **Sister App**, serving plain-language documentation for household **Users**, **Admins**, and **App Authors**. Hub-wide terms (**Hub**, **Admin**, **User**, **App**, **Sister App**, **Restriction**, **Tunnel**, **Recovery Kit**, **Release**, **Source**, **User Deletion**) are defined in [OllinOne's `GLOSSARY.md`](https://github.com/arthursyberg/OllinOne/blob/main/GLOSSARY.md).

## Language

**Help Page**:
A single plain-language Markdown document in `pages/` that answers one question for a **User**, **Admin**, or **App Author**, tagged with the **Checked Release** it was verified against.
_Avoid_: Article, doc, guide, screen

**Checked Release**:
The OllinOne **Release** that a **Help Page** was last verified against, displayed at the bottom of the page so **Admins** can tell if it may be out of date.
_Avoid_: Version, tested version

**Saved Copy**:
The complete set of **Help Pages** stored on a phone by the **Sister App**, along with the timestamp it was fetched, so help remains readable when the **Hub** or **Tunnel** is unreachable.
_Avoid_: Cache, offline bundle, downloaded pages

**Sister App**:
The mobile companion app (`fyi.ollinone.helpwiki.mobile`) for iOS and Android that connects to a **Hub** and keeps a **Saved Copy** of the **Help Pages**.
_Avoid_: Phone app, mobile app
