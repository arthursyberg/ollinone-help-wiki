# Bare React Native CLI for the Sister App

We use bare React Native CLI (`phone/`) built locally and on self-hosted/GitHub Actions CI with Xcode and Gradle—rather than Expo or EAS Build—so the **Sister App** has zero dependency on third-party hosted build or cloud services and stays 100% open source. Native capabilities use MIT-licensed community modules (`react-native-app-auth`, `react-native-vision-camera`, `react-native-keychain`, `@react-native-async-storage/async-storage`).

## Consequences

- Contributors and CI must maintain `ios/` and `android/` native projects directly and run Xcode/Gradle builds themselves, rather than delegating builds to a hosted service.
