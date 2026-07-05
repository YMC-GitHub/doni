# doni

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20WSL-0078D4.svg)](https://learn.microsoft.com/zh-cn/windows/wsl/)

> 🚀 Docker 智能初始化工具 - 专为 WSL/Alpine Linux 环境设计

## 📖 简介

`doni` (Docker Init) 是一个轻量级的 Docker 初始化工具，专为 **WSL (Windows Subsystem for Linux)** 和 **Alpine Linux** 环境设计。它能智能检测 Docker 运行状态，自动配置镜像加速器，并设置开机自启动。

### ✨ 核心特性

- 🧠 **智能检测** - 自动检测 Docker 是否已运行，避免重复初始化
- ⚡ **一键配置** - 自动配置国内镜像加速源，提升拉取速度
- 🔄 **开机自启** - 自动配置 OpenRC 服务，确保 Docker 开机启动
- 🎯 **强制模式** - 支持 `--force` 强制更新配置，便于维护
- 📦 **单文件发布** - 无外部依赖，单一二进制文件
- 🌈 **友好输出** - 彩色 Emoji 日志输出，操作状态一目了然

## 📥 安装


从 [Releases](https://github.com/ymc-github/doni/releases) 页面下载对应平台的二进制文件：

```bash
# 下载最新版本
wget https://github.com/ymc-github/doni/releases/latest/download/doni-linux-amd64 -O doni

# 添加执行权限
chmod +x doni

# 移动到系统路径
sudo mv doni /usr/local/bin/
```

## 🚀 快速开始

### 基本使用

```bash
# 直接在终端执行（首次启动会自动配置）
doni
```

### 开机自动执行

将以下内容添加到 `/etc/profile` 或 `~/.profile`：

```bash
# doni - Docker 智能初始化（脚本内部自动判断是否需要执行）
/usr/local/bin/doni
```

## 📖 命令选项

```bash
doni [选项]
```

| 选项 | 简写 | 说明 |
|------|------|------|
| `--help` | `-h` | 显示帮助信息 |
| `--version` | `-v` | 显示版本信息 |
| `--force` | `-f` | 强制模式：不检测 Docker 运行状态，直接更新配置 |

### 使用示例

```bash
# 1. 正常运行 - 智能检测
doni

# 输出示例：
# ✅ Docker already running (PID: 12345)
# ℹ️  Skipping setup (docker already initialized)
# ℹ️  Use --force to update configuration

# 2. 强制更新配置
doni --force
# 或
doni -f

# 3. 查看版本
doni --version

# 4. 查看帮助
doni --help
```

## 🔧 功能详解

### 1. 智能检测机制

工具启动时会自动检测 Docker 状态：

- ✅ **Docker 正在运行** → 跳过所有操作，避免重复配置
- ❌ **Docker 未运行** → 执行完整初始化流程
- 🔧 **强制模式** → 无论状态如何，强制执行更新

### 2. 自动配置内容

- 📝 **镜像加速器** - 自动配置国内主流镜像源
- 🌐 **网络监听** - 配置 Unix Socket + TCP (端口 2375)
- 🚀 **开机自启** - 自动生成 OpenRC 服务脚本
- 📊 **日志记录** - 输出日志到 `/var/log/dockerd.log`

### 3. 镜像加速源列表

工具会自动配置以下镜像加速器：

- docker.xuanyuan.me
- docker.1ms.run
- docker.m.daocloud.io
- mirror.aliyuncs.com
- dockerproxy.com
- docker.nju.edu.cn
- docker.mirrors.ustc.edu.cn
- 更多镜像源...

## 📂 生成的文件

| 文件路径 | 说明 |
|----------|------|
| `/etc/docker/daemon.json` | Docker 配置文件 |
| `/etc/init.d/dockerd` | OpenRC 启动脚本 |
| `/var/log/dockerd.log` | Docker 运行日志 |
| `/var/run/docker.pid` | Docker PID 文件 |


## 🐛 故障排查

### 1. Docker 启动失败

```bash
# 查看日志
cat /var/log/dockerd.log

# 手动启动测试
dockerd --host=unix:///var/run/docker.sock --host=tcp://0.0.0.0:2375
```

### 2. 镜像拉取慢

```bash
# 强制更新镜像源配置
doni --force

# 验证配置
docker info | grep -A5 "Registry Mirrors"
```


## 📋 系统要求

- **操作系统**: Linux / WSL (Windows Subsystem for Linux)
- **包管理器**: OpenRC (Alpine Linux 默认)
- **权限**: root 或 sudo 权限
- **依赖**: Docker Engine (dockerd)

## 📄 许可证

MIT 许可证 or Apache 2.0 许可证。

## 📞 联系与支持

- **项目地址**: [https://github.com/ymc-github/doni](https://github.com/ymc-github/doni)
- **问题反馈**: [Issues](https://github.com/ymc-github/doni/issues)
- **讨论交流**: [Discussions](https://github.com/ymc-github/doni/discussions)