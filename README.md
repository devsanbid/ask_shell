# ask

Turn a plain-English request into a real shell command.

```bash
ask "how to see all images in docker"
# docker images
```

`ask` inspects your OS, shell, and PATH, sends that context to [xAI](https://docs.x.ai), and prints one command. It does not run anything until you confirm.

## Install

Needs Go 1.26+ (this repo pins `1.26.6` via mise).

```bash
cd ask
make install          # installs to ~/.local/bin/ask
# or
make build            # writes ./bin/ask
```

Make sure `~/.local/bin` is on your `PATH`.

## API key

Get a key from [console.x.ai](https://console.x.ai) and export it:

```bash
export XAI_API_KEY=...
```

Optional:

```bash
export ASK_MODEL=grok-4.6
export ASK_BASE_URL=https://api.x.ai/v1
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
| `--timeout` | API timeout (default `45s`) |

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
