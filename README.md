# sandbox

The disposable target of the live tests of the GregoireF tools
([iac ADR 0015](https://github.com/GregoireF/iac/blob/main/docs/adr/0015-fleet-topology.md)):
real pull requests, stacks, merges of every kind, tags and rulesets.

Nothing here is meant to be used. Each test cleans up after itself; a daily janitor removes
what a failed run left behind. Its settings come from [iac](https://github.com/GregoireF/iac).

| Tool | Live test | Access |
| --- | --- | --- |
| [ship-it](https://github.com/GregoireF/ship-it) | `nightly-real.yml`, every night | GitHub App `ship-it-sandbox-runner`, from ship-it's `sandbox` environment |
| [actionshelf](https://github.com/GregoireF/actionshelf) | each catalog release candidate, before it is tagged: `sync --catalog-sha`, then a pull request where every job and `gate` pass | The owner, by hand ([release the catalog](https://github.com/GregoireF/actionshelf/blob/main/docs/how-to/release-the-catalog.md)) |
