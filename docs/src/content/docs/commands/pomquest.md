---
title: pomquest
description: Don't die, and get stuff done!
---

Don't die, and get stuff done!

## Usage

```bash
pomquest
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -c, --config | string | config file path |
| -t, --time | string | timer lengths for testing: work,rest,long rest in minutes, or seconds with an s suffix (e.g. 5s,3s,10) |
| -v, --version | bool | print version information |


## Available Commands


- [`completion`](/commands/completion) - Generate shell completion scripts
- [`config`](/commands/config) - View or edit configuration
- [`config-init`](/commands/config-init) - Generate a default config file

## Source

See [root.go](https://github.com/imdevan/pomquest/blob/main/cmd/pomquest/root.go) for implementation details.
