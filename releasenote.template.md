## Installation

This release adds the modern `run`, `doctor`, `hosts`, `config`, `version`, and
`completion` command interface, stable JSON/NDJSON output, dry-run planning,
and per-target output files. Existing flag-first command lines remain supported.

Debian packages are built with `dpkg-deb`, which removes the build-time
dependency on `blakesmith/ar`.

This build uses Go 1.27.4. The updated SSH library drops DSA (`ssh-dss`) support.
Replace DSA keys with Ed25519, ECDSA, or RSA keys before upgrading.

### macOS / Linux

```bash
curl -fsSL https://raw.githubusercontent.com/masahide/gopssh/main/install.sh | sh
```

To uninstall:

```bash
curl -fsSL https://raw.githubusercontent.com/masahide/gopssh/main/uninstall.sh | sh
```

### Linux

For RHEL/CentOS:


```bash
# x86_64
sudo yum install https://github.com/masahide/gopssh/releases/latest/download/__amd64rpm__

# ARM
sudo yum install https://github.com/masahide/gopssh/releases/latest/download/__arm64rpm__
```


For Ubuntu/Debian:

```bash
# x86_64
wget -qO /tmp/gopssh.deb https://github.com/masahide/gopssh/releases/latest/download/__amd64deb__
sudo dpkg -i /tmp/gopssh.deb

# ARM
wget -qO /tmp/gopssh.deb https://github.com/masahide/gopssh/releases/latest/download/__arm64deb__
sudo dpkg -i /tmp/gopssh.deb
```
