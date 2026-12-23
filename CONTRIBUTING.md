# Contributing

Bug fixes, documentation and focused improvements are welcome. For anything
that adds a dependency, a layer or a feature, open an issue first so we can
agree on the approach before you spend time on it.

1. Fork the repository and create a branch.
2. Set up the project as described in the [README](README.md#run-it).
3. Make the change, with a test that fails without it.
4. Run `make check`, and `make test-db` if you touched the PostgreSQL adapter.
5. Open a pull request that says what changed and why.

The import rules in [docs/architecture.md](docs/architecture.md) are not
negotiable within a feature PR. If one gets in your way, open an issue about
the rule.

Be respectful and assume good intent. Maintainers may remove comments and block
people who are not.
