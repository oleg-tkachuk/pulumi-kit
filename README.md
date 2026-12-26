# pulumi-kit

[![CI](https://github.com/oleg-tkachuk/pulumi-kit/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/oleg-tkachuk/pulumi-kit/actions/workflows/ci.yaml)
[![release](https://img.shields.io/github/v/release/oleg-tkachuk/pulumi-kit?sort=semver&label=release&cacheSeconds=3600)](https://github.com/oleg-tkachuk/pulumi-kit/releases/latest)
[![go](https://img.shields.io/github/go-mod/go-version/oleg-tkachuk/pulumi-kit?logo=go&logoColor=white&label=go&cacheSeconds=3600)](go.mod)
[![license: MIT](https://img.shields.io/github/license/oleg-tkachuk/pulumi-kit?label=license&cacheSeconds=3600)](LICENSE)

[![Pulumi](https://img.shields.io/badge/Pulumi-8A3391?logo=pulumi&logoColor=white)](https://www.pulumi.com)
[![Task](https://img.shields.io/badge/Task-29BEB0?logo=task&logoColor=white)](https://taskfile.dev)

Command-line tools for driving Pulumi from a Taskfile or CI job. Each one
exists because Pulumi's own answer to a mistake is silence.

## Contents

- [The commands](#the-commands)
- [Quick start](#quick-start)
- [Using them from a Taskfile](#using-them-from-a-taskfile)
- [As a Go library](#as-a-go-library)
- [Documentation](#documentation)
- [Licence](#licence)

## The commands

| Command | What it answers |
|---------|-----------------|
| [`target`](cmd/target) | which URNs does this name mean, does it name anything at all, and what is there to name |
| [`stack`](cmd/stack) | does this stack exist, make sure it does, what is its reference |

## Quick start

Nothing to install. `go run` fetches the pinned version when a task needs it,
so neither command enters your `go.mod`:

```bash
go run github.com/oleg-tkachuk/pulumi-kit/cmd/target@latest -h
go run github.com/oleg-tkachuk/pulumi-kit/cmd/stack@latest -h
```

Requires the `pulumi` CLI on `PATH` and at least the Go version on the `go` line
of [go.mod](go.mod). CI proves the packages behind both commands against the version pinned in [ci.yaml](.github/workflows/ci.yaml)
(`PULUMI_VERSION`); Renovate proposes each new release as a pull request.

## Using them from a Taskfile

Written for [Task](https://taskfile.dev) — the runner whose
[`vars`](https://taskfile.dev/reference/schema#variable) and
[`cmds`](https://taskfile.dev/reference/schema#task) this uses. Pin a tag
rather than `@latest` anywhere a build has to be reproducible — the release
badge above says which one is current:

```yaml
vars:
  KIT: 'go run github.com/oleg-tkachuk/pulumi-kit/cmd/target@v0.4.1'
tasks:
  apply:
    cmds:
      - |
        targets="$({{.KIT}} -dir "{{.dir}}" -stack "{{.stack}}" "{{.target}}" \
          | awk '{printf " --target %s", $0}')"
        pulumi --non-interactive --cwd "{{.dir}}" --stack "{{.stack}}" up --yes ${targets}
```

The same URNs work for `--exclude` — print `--exclude %s` instead of
`--target %s` to apply everything **but** the selection. That flag is worth
the wrapper as much as `--target` is: an `--exclude` pattern that matches
nothing also succeeds and excludes nothing.

## As a Go library

`target` is also a package, for a Go program that drives Pulumi itself:

```go
import "github.com/oleg-tkachuk/pulumi-kit/target"

urns, err := target.Resolve(ctx, target.Stack{Dir: "infra", Name: "dev"},
	"traefik,group:Ingress", "acme")
```

It refuses what the command refuses, before the CLI runs; `target.List` is
`-list`. Each URN goes to Pulumi as its own `--target` argument.

`stack` is one too — `stack.Ensure`, `stack.Exists`, `stack.Reference` — with
the same checks:

```go
import "github.com/oleg-tkachuk/pulumi-kit/stack"

state, err := stack.Ensure(ctx, "infra", "dev") // stack.StateCreated or stack.StateExisting
```

## Documentation

| Document | Open it when |
|----------|--------------|
| [cmd/target](cmd/target) | you need the selector syntax and what each refusal means |
| [cmd/stack](cmd/stack) | you need the three subcommands and what each prints |
| [docs/design.md](docs/design.md) | you want to know why it is shaped this way |
| [docs/ci.md](docs/ci.md) | you are changing what lands, or working out why a check ran |
| [docs/releases.md](docs/releases.md) | you want to know how a version gets cut |

Extracted from [hetzner-iac](https://github.com/oleg-tkachuk/hetzner-iac),
where both tools were repository-local and neither needed to be.

## Licence

MIT — see [LICENSE](LICENSE).
