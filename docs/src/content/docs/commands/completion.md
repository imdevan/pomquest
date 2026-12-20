---
title: completion
description: Generate shell completion scripts
---

Examples:
  pomquest completion bash > /etc/bash_completion.d/pomquest
  pomquest completion zsh > ~/.zsh/completion/_pomquest
  pomquest completion fish > ~/.config/fish/completions/pomquest.fish
  pomquest completion powershell > pomquest.ps1

## Usage

```bash
pomquest completion [bash|zsh|fish|powershell]
```

## Source

See [completion.go](https://github.com/imdevan/pomquest/blob/main/cmd/pomquest/completion.go) for implementation details.
