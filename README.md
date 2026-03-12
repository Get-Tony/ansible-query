# ansible-query

CLI query engine for `ansible-inventory --graph --vars`.

**Repository:** https://github.com/get-tony/ansible-query

## Overview

Query your Ansible inventory graph using subcommands with positional arguments. Pipe inventory output or provide a graph file:

```bash
ansible-inventory --graph --vars | ansible-query hosts prod_web
ansible-query --graph-file inventory.graph hosts prod_web
ansible-query --graph-file inventory.graph groups prod-web-1
ansible-query --graph-file inventory.graph vars host prod-web-1
ansible-query --graph-file inventory.graph vars group prod_web
```

## Build and Install

Build from source:

```bash
make build          # builds to build/bin/ansible-query
make test           # run tests
make install        # install to ~/.local (or PREFIX=/opt/local make install)
make uninstall      # remove from prefix
make install-system # install to /usr/local (uses sudo)
make uninstall-system
```

Or use the scripts directly:

```bash
./scripts/build.sh [--version v1.0.0]
./scripts/test.sh [--race] [--cover]
./scripts/install.sh [--prefix ~/.local]
./scripts/uninstall.sh [--prefix ~/.local]
```

Install deploys the binary, man page, and bash completion.

## Packaging

Create distribution packages (tar.gz):

```bash
make package        # VERSION=v1.0.0 make package
```

Outputs go to `build/dist/`:
- `ansible-query_1.0.0_linux_amd64.tar.gz` + `.sha256`

## Quick Start

1. Generate inventory graph: `ansible-inventory -i inventory.yml --graph --vars > inventory.graph`
2. Query with subcommands:

| Command | Description |
|---------|-------------|
| `hosts GROUP [--where var=value]` | List hosts in a group |
| `groups HOST` | List groups containing a host |
| `vars host HOST` | Show variables for a host |
| `vars group GROUP` | Show variables for a group |

Examples:

```bash
ansible-query --graph-file inventory.graph hosts prod_web
ansible-query --graph-file inventory.graph groups prod-web-1
ansible-query --graph-file inventory.graph vars host prod-web-1
ansible-query --graph-file inventory.graph vars group prod_web
ansible-query --graph-file inventory.graph hosts prod_web --where env=production
```

## Options

Shared flags (before subcommand):

- `--graph-file <path>` - Path to inventory graph file (or pipe to stdin)
- `--json` - JSON output
- `--no-color` - Disable ANSI colors

## Shell Completion

```bash
source <(ansible-query completion bash)
```

## License

See [LICENSE](LICENSE) file.
