# Str

String helpers for the terminal

## Installation

Download a pre-built binary from the [Releases](https://github.com/michielnijenhuis/str/releases) page—no Go installation required.

### Homebrew

```bash
$ brew install michielnijenhuis/tap/str
```

### Install script

```bash
$ curl -fsSL https://raw.githubusercontent.com/michielnijenhuis/str/main/bin/install.sh | sh
```

### Manually

Replace `<VERSION>`, `<OS>` (`linux` or `darwin`), and `<ARCH>` (`amd64` or `arm64`) with your target release and machine architecture:

```bash
VERSION="v1.7.0"
OS="darwin"
ARCH="arm64"

$ curl -fsSL "https://github.com/michielnijenhuis/str/releases/download/${VERSION}/str_${VERSION}_${OS}_${ARCH}.tar.gz" -o /tmp/str.tar.gz
$ tar -xzf /tmp/str.tar.gz -C /tmp
$ sudo install -m 0755 "/tmp/str" /usr/local/bin/str
$ rm -f /tmp/str.tar.gz "/tmp/str"
```

Verify the installation:

```bash
$ str --version
```

### Windows (PowerShell)

Download the matching `.zip` archive (`windows_amd64` or `windows_arm64`) from the [Releases](https://github.com/michielnijenhuis/str/releases) page, extract `str.exe`, and add its folder to your `PATH`.
