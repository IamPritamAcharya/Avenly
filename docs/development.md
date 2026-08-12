# Development

Install tools and Git hooks with `task setup`. Start the local stack with `task docker:up`.

The Android emulator reaches the API at `http://10.0.2.2:8080`; use `--dart-define=API_BASE_URL=http://10.0.2.2:8080`. A physical device needs the host machine's LAN address instead.
