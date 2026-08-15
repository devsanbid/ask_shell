# ask

Turn a plain-English request into a real shell command.

```bash
ask "how to see all images in docker"
# docker images
```

`ask` inspects your OS, shell, and PATH, asks Grok for one command, and does not run it until you confirm.

By default it uses the **Grok CLI you already logged into** (`grok login`). That is your grok.com / SuperGrok account, not a paid `XAI_API_KEY`.

## Install

Needs Go 1.26+ (this repo pins `1.26.6` via mise).

```bash
cd ask
make install          # installs to ~/.local/bin/ask
# or
make build            # writes ./bin/ask
```

Make sure `~/.local/bin` is on your `PATH`.

## Backend

Default (`--provider auto`):

1. Use `grok` if it is installed and you have run `grok login`
2. Otherwise use the paid xAI API if `XAI_API_KEY` is set

```bash
ask "how to see all images in docker"          # prefers Grok CLI
ask --provider grok "disk usage"
ask --provider api "disk usage"               # requires XAI_API_KEY
```

Grok CLI and the xAI API are **different products**. The CLI uses your grok.com subscription. The API at [console.x.ai](https://console.x.ai) is billed separately and needs credits.

Optional:

```bash
export ASK_PROVIDER=grok
export ASK_MODEL=grok-4.6
export XAI_API_KEY=...          # only for --provider api
```

## Usage

```bash
ask "how to see all images in docker"
ask --print "list listening tcp ports"
ask --yes "show git status"
ask --context
```

| Flag | Meaning |
|---|---|
| `--print` | print only the command; never run |
| `--yes` / `-y` | run without asking (blocked if dangerous) |
| `--force` | allow `--yes` on a dangerous command |
| `--context` | print detected OS, shell, and tools |
| `--model` | override `ASK_MODEL` |
| `--provider` | `auto` (default), `grok`, or `api` |
| `--timeout` | request timeout (default `45s`) |

Piped or non-interactive output prints just the command, so this works:

```bash
ask --print "disk usage of the current directory"
```

## Safety

The model may mark a command dangerous. `ask` also checks locally for things like `rm -rf`, `dd` to a disk, `mkfs`, `curl | sh`, `docker system prune`, and `git push --force`.

- Interactive: you must confirm. Dangerous commands require typing `yes`.
- `--yes` will not run a dangerous command unless you also pass `--force`.

## Development

```bash
make test
make build
./bin/ask --version
```
