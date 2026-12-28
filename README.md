# plugin-log

`charly log <deployment>` for OpenCharly (`subcommand:log`).

The command prints the log output of a deployment, what it wrote to stdout on stdout and what it
wrote to stderr on stderr. With `--follow` it keeps printing until you end it with Ctrl-C. It changes nothing.

## What it provides

| Key | Word | Rows |
|---|---|---|
| `subcommand` | `log` | `run` |

## How to use it

```bash
charly log <deployment>
charly log <deployment> --follow
```
