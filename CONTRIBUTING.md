# Contributing to Midenscan Backend

Thank you for taking the time to contribute. Bug reports, fixes, features and documentation are all
welcome.

## How we work

All changes land through pull requests against `main`.

1. Fork the repository and create a branch from `main`.
2. Make your change. Add or update tests where behaviour changes.
3. Run `make fmt`, `make vet` and `make test`, and `make lint` if you have the tools installed
   (`make tools`).
4. Open a pull request. Describe what changed and why, and link the issue if there is one.

Maintainers review every pull request. CI must pass before merge.

## Developer Certificate of Origin

This project uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO)
instead of a contributor licence agreement. By signing off a commit you certify that you wrote the
change or otherwise have the right to submit it under the project's MIT licence.

Sign off every commit:

```bash
git commit -s -m "Describe the change"
```

This adds a `Signed-off-by: Your Name <you@example.com>` trailer. Commits without a sign-off cannot be
merged.

## Reporting bugs

Use [GitHub issues](https://github.com/gateway-fm/midenscan-backend/issues). A good report has:

- a short summary and the network (mainnet, testnet or devnet) where it happened;
- the GraphQL query and variables that reproduce it;
- what you expected and what actually happened.

Security issues are not bugs for the tracker. Follow [SECURITY.md](SECURITY.md) instead.

## Code style

Go, formatted with `gofmt` and linted by the repository's golangci-lint configuration
(`.golangci.yml`). Regenerate the gqlgen code with `make generate` when you change
`api/schema.graphql`. Add database changes as a new numbered migration under `db/migrations/`.

## Licence

By contributing you agree that your contributions are licensed under the [MIT License](LICENSE).
