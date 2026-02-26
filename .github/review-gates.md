# Review Gates

Configure branch protection for `main` with these required settings:

1. Require a pull request before merging.
2. Require at least 1 approval on all pull requests.
3. Require review from Code Owners.
4. Dismiss stale pull request approvals on new commits.
5. Require status checks to pass before merge:
   - `go`
   - `web`
   - `ios-touch`
   - `foundation-smoke`

Path ownership is defined in `.github/CODEOWNERS`, with extra protection for:

- `packages/protocol/`
- `packages/control-backend/`
- `infra/`
- `.github/workflows/`
