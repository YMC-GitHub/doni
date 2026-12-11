```markdown
# doni

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20WSL-0078D4.svg)](https://learn.microsoft.com/en-us/windows/wsl/)

> 🚀 Smart Docker initialization tool - Designed for WSL/Alpine Linux environments

## 📖 Introduction

`doni` (Docker Init) is a lightweight Docker initialization tool designed specifically for **WSL (Windows Subsystem for Linux)** and **Alpine Linux** environments. It intelligently detects Docker runtime status, automatically configures registry mirrors, and sets up auto-start on boot.

### ✨ Key Features

- 🧠 **Smart Detection** - Automatically detects if Docker is already running to avoid re-initialization
- ⚡ **One-Click Setup** - Automatically configures registry mirrors for faster image pulling
- 🔄 **Auto-Start** - Configures OpenRC service to ensure Docker starts on boot
- 🎯 **Force Mode** - Supports `--force` to force update configuration for maintenance
- 📦 **Single Binary** - no external dependencies
- 🌈 **User-Friendly Output** - Colorful emoji logs for clear operation status

## 📥 Installation

Download the binary for your platform from the [Releases](https://github.com/ymc-github/doni/releases) page:

```bash
# Download the latest version
wget https://github.com/ymc-github/doni/releases/latest/download/doni-linux-amd64 -O doni

# Add execute permission
chmod +x doni

# Move to system path
sudo mv doni /usr/local/bin/
```

## 🚀 Quick Start

### Basic Usage

```bash
# Run directly in terminal (auto-configures on first start)
doni
```

### Auto-Start on Login

Add the following to `/etc/profile` or `~/.profile`:

```bash
# doni - Smart Docker initialization (auto-detects if execution is needed)
/usr/local/bin/doni
```

## 📖 Command Options

```bash
doni [options]
```

| Option | Short | Description |
|--------|-------|-------------|
| `--help` | `-h` | Show help information |
| `--version` | `-v` | Show version information |
| `--force` | `-f` | Force mode: update configuration without checking Docker status |

### Usage Examples

```bash
# 1. Normal run - smart detection
doni

# Example output:
# ✅ Docker already running (PID: 12345)
# ℹ️  Skipping setup (docker already initialized)
# ℹ️  Use --force to update configuration

# 2. Force update configuration
doni --force
# or
doni -f

# 3. Check version
doni --version

# 4. Show help
doni --help
```

## 🔧 Detailed Features

### 1. Smart Detection Mechanism

The tool automatically detects Docker status on startup:

- ✅ **Docker is running** → Skip all operations to avoid redundant configuration
- ❌ **Docker is not running** → Execute full initialization process
- 🔧 **Force mode** → Execute updates regardless of status

### 2. Automatic Configuration

- 📝 **Registry Mirrors** - Automatically configures popular registry mirrors
- 🌐 **Network Listeners** - Configures Unix Socket + TCP (port 2375)
- 🚀 **Auto-Start** - Generates OpenRC service script
- 📊 **Logging** - Outputs logs to `/var/log/dockerd.log`

### 3. Registry Mirrors List

The tool automatically configures the following registry mirrors:

- docker.xuanyuan.me
- docker.1ms.run
- docker.m.daocloud.io
- mirror.aliyuncs.com
- dockerproxy.com
- docker.nju.edu.cn
- docker.mirrors.ustc.edu.cn
- And more...

## 📂 Generated Files

| File Path | Description |
|-----------|-------------|
| `/etc/docker/daemon.json` | Docker configuration file |
| `/etc/init.d/dockerd` | OpenRC startup script |
| `/var/log/dockerd.log` | Docker runtime logs |
| `/var/run/docker.pid` | Docker PID file |


## 🐛 Troubleshooting

### 1. Docker Failed to Start

```bash
# Check logs
cat /var/log/dockerd.log

# Manual startup test
dockerd --host=unix:///var/run/docker.sock --host=tcp://0.0.0.0:2375
```

### 2. Slow Image Pulling

```bash
# Force update registry mirror configuration
doni --force

# Verify configuration
docker info | grep -A5 "Registry Mirrors"
```

### 3. Permission Issues

```bash
# Ensure execute permission
chmod +x /usr/local/bin/doni

# Run with sudo if needed
sudo doni
```

### 4. doni Not Found

```bash
# Check if in PATH
which doni

# If not, create a symlink
sudo ln -s /usr/local/bin/doni /usr/bin/doni
```

## 📋 System Requirements

- **Operating System**: Linux / WSL (Windows Subsystem for Linux)
- **Init System**: OpenRC (Alpine Linux default)
- **Permissions**: root or sudo access
- **Dependencies**: Docker Engine (dockerd)

## 📄 License

MIT License or Apache 2.0 License.

## 📞 Contact & Support

- **Project URL**: [https://github.com/ymc-github/doni](https://github.com/ymc-github/doni)
- **Issue Tracker**: [Issues](https://github.com/ymc-github/doni/issues)
- **Discussions**: [Discussions](https://github.com/ymc-github/doni/discussions)

---

> 💡 **Tip**: `doni` is designed as a single binary with no external dependencies, ready to use out-of-the-box. Perfect for quickly setting up Docker environments in WSL/Alpine Linux.

> 🎯 **Name Origin**: doni = **D**ocker **Ini**t - simple and memorable.

---

## ⭐ Show Your Support

If this project helps you, please give it a Star ⭐!
