# Security

Lumio apps run locally, make no network connections and collect no data. If you find a bug that could harm a user (for example a crash that loses data, or a download that does not match `SHA256SUMS.txt`), open an issue with steps to reproduce. Please do not include secrets or personal data in reports.

Releases are built by the public GitHub Actions workflow in this repository. Verify a ZIP against `SHA256SUMS.txt` from the same release before running it.
