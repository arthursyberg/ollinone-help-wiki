# Monorepo for App, pages, and Sister App

We keep the Go web **App**, the Markdown **Help Pages**, and the React Native **Sister App** (`phone/`) in a single repository (`arthursyberg/ollinone-help-wiki`) rather than splitting the **Sister App** into its own repo. Both apps exist solely to serve the same 15 **Help Pages** and share the same contract (`GET /phone/pages`), so keeping them together avoids cross-repo coordination and lets App Authors see a complete **App** + **Sister App** example in one place.

## Consequences

- CI runs Go, Markdown/page, and React Native checks from one repo, and **Help Page** edits stay decoupled from native store releases because the **Sister App** fetches pages from the **App** at runtime.
