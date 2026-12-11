package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	Version = "1.0.0"
	Author  = "ymc-github <yemiancheng1993@163.com> 2026-12-12"
	// 状态符号
	SymbolSuccess = "✅"
	SymbolFailed  = "❌"
	SymbolInfo    = "ℹ️"
	SymbolWarning = "⚠️"
	SymbolRocket  = "🚀"
)

// ============================================
// 全局变量
// ============================================

var (
	AppName string // 可执行文件名
)

// ============================================
// 命令行参数
// ============================================

var (
	showHelp    bool
	showVersion bool
	forceMode   bool
	showAuthor  bool
)

func init() {
	// 获取可执行文件名
	AppName = filepath.Base(os.Args[0])

	flag.BoolVar(&showHelp, "help", false, "显示帮助信息")
	flag.BoolVar(&showHelp, "h", false, "显示帮助信息（简写）")
	flag.BoolVar(&showVersion, "version", false, "显示版本信息")
	flag.BoolVar(&showVersion, "v", false, "显示版本信息（简写）")
	flag.BoolVar(&showAuthor, "author", false, "显示作者信息")
	flag.BoolVar(&forceMode, "force", false, "强制模式：不检测docker是否运行，直接更新配置")
	flag.BoolVar(&forceMode, "f", false, "强制模式：不检测docker是否运行，直接更新配置（简写）")

	flag.Usage = func() { printHelp() }
}

// ============================================
// 辅助函数
// ============================================

// 显示帮助信息
func printHelp() {
	helpText := `{bin} - Docker初始化工具

用法:
  {bin} [选项]
  {bin} <子命令> [子命令选项]

选项:
  -h, --help     显示帮助信息
  -v, --version  显示版本信息
  -f, --force    强制模式：不检测docker是否运行，直接更新配置
  --author       显示作者信息

子命令（大小写不敏感）:
  Docker/Running/check        检查docker是否正在运行
  Dockerd/Cmd/print           打印dockerd启动命令
  Dockerd/stop                停止dockerd
  Dockerd/start               启动dockerd
  Dockerd/status/check        检查dockerd守护进程状态
  Dockerd/StartOnBoot/Cancel  取消dockerd开机启动
  Dockerd/StartOnBoot/Ok      设置dockerd开机启动
  Registry/Mirrors/Print      打印registry mirrors

说明:
  默认情况下，如果docker已在运行，则跳过所有操作。
  使用 --force 选项可以强制更新配置并重启docker。

示例:
  {bin}                                  # 正常运行（检测docker状态）
  {bin} --force                          # 强制更新配置
  {bin} -f                               # 强制更新配置（简写）
  {bin} Docker/Running/check             # 检查docker是否正在运行
  {bin} Dockerd/Cmd/print                # 打印dockerd启动命令
  {bin} Dockerd/stop                     # 停止dockerd
  {bin} Dockerd/start                    # 启动dockerd
  {bin} Dockerd/status/check             # 检查dockerd守护进程状态
  {bin} Dockerd/StartOnBoot/Cancel       # 取消dockerd开机启动
  {bin} Dockerd/StartOnBoot/Ok           # 设置dockerd开机启动
  {bin} Registry/Mirrors/Print           # 打印registry mirrors

版本: {version}
`
	replacer := strings.NewReplacer(
		"{bin}", AppName,
		"{version}", Version,
	)
	fmt.Print(replacer.Replace(helpText))
}

// 显示版本信息
func printVersion() {
	fmt.Printf("%s\n", Version)
}

// 检查docker是否正在运行
func isDockerRunning() bool {
	cmd := exec.Command("docker", "info")
	cmd.Stderr = io.Discard
	cmd.Stdout = io.Discard
	err := cmd.Run()
	return err == nil
}

// 获取dockerd进程PID
func getDockerPID() string {
	cmd := exec.Command("pgrep", "dockerd")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// 打印带颜色的状态信息
func infoStatus(msg string, status int) {
	if status == 0 {
		fmt.Printf("%s %s\n", SymbolSuccess, msg)
	} else {
		fmt.Printf("%s %s\n", SymbolFailed, msg)
	}
}

// 打印步骤标题
func infoStep(msg string) {
	const maxLen = 60
	msgLen := len(msg)
	fillLength := (maxLen - msgLen + 2) / 2
	if fillLength < 0 {
		fillLength = 0
	}
	padding := strings.Repeat("-", fillLength)
	result := fmt.Sprintf("%s-%s-%s", padding, msg, padding)
	if len(result) > maxLen {
		result = result[:maxLen]
	}
	fmt.Println(result)
}

// 检查命令执行结果
func checkResult(msg string, flagExit bool, err error) {
	if err == nil {
		fmt.Printf("%s %s\n", SymbolSuccess, msg)
	} else {
		fmt.Printf("%s %s\n", SymbolFailed, msg)
		if flagExit {
			os.Exit(1)
		}
	}
}

// ============================================
// 核心功能函数
// ============================================

// 创建docker daemon配置文件
func createDockerDaemonConfigFile() error {
	// 创建目录
	if err := os.MkdirAll("/etc/docker", 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	config := `{
    "registry-mirrors" : [
    "https://docker.xuanyuan.me",
    "https://docker.1ms.run",
    "https://docker.m.daocloud.io",
    "https://docker.registry.cyou",
    "https://docker-cf.registry.cyou",
    "https://dockercf.jsdelivr.fyi",
    "https://docker.jsdelivr.fyi",
    "https://dockertest.jsdelivr.fyi",
    "https://mirror.aliyuncs.com",
    "https://dockerproxy.com",
    "https://mirror.baidubce.com",
    "https://docker.m.daocloud.io",
    "https://docker.nju.edu.cn",
    "https://docker.mirrors.sjtug.sjtu.edu.cn",
    "https://docker.mirrors.ustc.edu.cn",
    "https://mirror.iscas.ac.cn",
    "https://docker.rainbond.cc",
    "https://do.nark.eu.org",
    "https://dc.j8.work",
    "https://dockerproxy.com",
    "https://gst6rzl9.mirror.aliyuncs.com",
    "https://registry.docker-cn.com",
    "http://hub-mirror.c.163.com",
    "http://mirrors.ustc.edu.cn/",
    "https://mirrors.tuna.tsinghua.edu.cn/",
    "http://mirrors.sohu.com/" 
    ],
    "insecure-registries" : [
        "registry.docker-cn.com",
        "docker.mirrors.ustc.edu.cn"
    ]
}`

	return os.WriteFile("/etc/docker/daemon.json", []byte(config), 0644)
}

// 获取WSL IP
func getWslIP() string {
	cmd := exec.Command("ip", "addr", "show", "eth0")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	re := regexp.MustCompile(`inet\s+(\d+\.\d+\.\d+\.\d+)/`)
	for scanner.Scan() {
		line := scanner.Text()
		if matches := re.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}

// 准备dockerd命令
func prepareDockerdCmd() string {
	wslip := getWslIP()
	_ = wslip // 暂未使用，保留

	// 使用最常用的配置
	return "dockerd --host=unix:///var/run/docker.sock --host=tcp://0.0.0.0:2375 --tls=false --config-file=/etc/docker/daemon.json &> /var/log/dockerd.log &"
}

// 停止dockerd
func stopDockerd() error {
	// 通过pid文件停止
	if _, err := os.Stat("/var/run/docker.pid"); err == nil {
		data, err := os.ReadFile("/var/run/docker.pid")
		if err == nil {
			pid := strings.TrimSpace(string(data))
			if pid != "" {
				cmd := exec.Command("kill", pid)
				cmd.Run()
				os.Remove("/var/run/docker.pid")
			}
		}
	}

	// 使用pkill强制停止
	cmd := exec.Command("pkill", "-9", "dockerd")
	cmd.Run()
	return nil
}

// 启动dockerd
func startDockerd(cmdStr string) error {
	fmt.Printf("启动命令: %s\n", cmdStr)
	cmd := exec.Command("sh", "-c", cmdStr)
	if err := cmd.Start(); err != nil {
		return err
	}
	// 等待3秒让docker启动
	time.Sleep(3 * time.Second)
	return nil
}

// 检查docker守护进程状态
func checkDockerDaemonStatus() error {
	if isDockerRunning() {
		pid := getDockerPID()
		infoStatus(fmt.Sprintf("Docker启动成功 (PID: %s)", pid), 0)
		return nil
	}

	infoStatus("Docker启动失败 (请检查 /var/log/dockerd.log)", 1)
	// 显示日志
	if data, err := os.ReadFile("/var/log/dockerd.log"); err == nil {
		fmt.Println(string(data))
	}
	return fmt.Errorf("docker启动失败")
}

// 取消开机启动
func unregisterDockerdOnLogin() error {
	// 检查/etc/rc.local是否存在
	if _, err := os.Stat("/etc/rc.local"); err != nil {
		return nil
	}

	// 读取文件
	data, err := os.ReadFile("/etc/rc.local")
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	var newLines []string
	for _, line := range lines {
		if !strings.Contains(line, "dockerd") {
			newLines = append(newLines, line)
		}
	}

	return os.WriteFile("/etc/rc.local", []byte(strings.Join(newLines, "\n")), 0644)
}

// 设置开机启动
func startDockerdOnBoot(cmdStr string) error {
	// 提取dockerd参数
	dockerArgs := strings.TrimPrefix(cmdStr, "dockerd")
	dockerArgs = strings.TrimSuffix(dockerArgs, "&")
	dockerArgs = strings.TrimSpace(dockerArgs)

	initScript := fmt.Sprintf(`#!/sbin/openrc-run
command="dockerd"
command_args="%s"
command_background=true
`, dockerArgs)

	if err := os.WriteFile("/etc/init.d/dockerd", []byte(initScript), 0755); err != nil {
		return err
	}

	// 添加到启动项
	cmd := exec.Command("rc-update", "add", "dockerd", "default")
	cmd.Run() // 忽略错误

	return nil
}

// 获取registry mirrors
func getRegistryMirrors() {
	cmd := exec.Command("docker", "info")
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("无法获取registry mirrors")
		return
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	found := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), "registry mirrors") {
			found = true
		}
		if found {
			fmt.Println(line)
			if strings.TrimSpace(line) == "" {
				break
			}
		}
	}
}

// ============================================
// 子命令处理
// ============================================

// 运行子命令，返回是否已处理
// 子命令大小写不敏感：统一转为小写后再匹配
func runSubCommand(subCmd string) bool {
	switch strings.ToLower(subCmd) {
	case "docker/running/check":
		if isDockerRunning() {
			pid := getDockerPID()
			infoStatus(fmt.Sprintf("Docker is running (PID: %s)", pid), 0)
			os.Exit(0)
		}
		infoStatus("Docker is not running", 1)
		os.Exit(1)

	case "dockerd/cmd/print":
		fmt.Println(prepareDockerdCmd())
		os.Exit(0)

	case "dockerd/stop":
		err := stopDockerd()
		infoStatus("stop docker daemon", mapErrorToStatus(err))
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)

	case "dockerd/start":
		err := startDockerd(prepareDockerdCmd())
		infoStatus("start docker daemon", mapErrorToStatus(err))
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)

	case "dockerd/status/check":
		err := checkDockerDaemonStatus()
		infoStatus("check docker daemon status", mapErrorToStatus(err))
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)

	case "dockerd/startonboot/cancel":
		err := unregisterDockerdOnLogin()
		infoStatus("cancel dockerd start on boot", mapErrorToStatus(err))
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)

	case "dockerd/startonboot/ok":
		err := startDockerdOnBoot(prepareDockerdCmd())
		infoStatus("set dockerd start on boot", mapErrorToStatus(err))
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)

	case "registry/mirrors/print":
		getRegistryMirrors()
		os.Exit(0)
	}
	return false
}

// ============================================
// 主函数
// ============================================

func main() {
	// 解析命令行参数
	flag.Parse()

	// 处理帮助
	if showHelp {
		printHelp()
		os.Exit(0)
	}

	// 处理版本
	if showVersion {
		printVersion()
		os.Exit(0)
	}

	// 处理作者
	if showAuthor {
		fmt.Println(Author)
		os.Exit(0)
	}

	// 处理子命令（第一个非flag参数）
	if args := flag.Args(); len(args) > 0 {
		if runSubCommand(args[0]) {
			return
		}
		fmt.Printf("%s Unknown subcommand: %s\n", SymbolFailed, args[0])
		fmt.Printf("%s Use --help to see available subcommands\n", SymbolInfo)
		os.Exit(1)
	}

	// ============================================
	// 检查docker运行状态（除非强制模式）
	// ============================================
	if !forceMode {
		if isDockerRunning() {
			pid := getDockerPID()
			fmt.Printf("%s Docker already running (PID: %s)\n", SymbolSuccess, pid)
			fmt.Printf("%s Skipping setup (docker already initialized)\n", SymbolInfo)
			fmt.Printf("%s Use --force to update configuration\n", SymbolInfo)
			os.Exit(0)
		}
	} else {
		fmt.Println("============================================")
		fmt.Printf("%s Force mode enabled - updating configuration\n", SymbolWarning)
		fmt.Println("============================================")
	}

	// ============================================
	// docker未运行或强制模式，执行完整初始化
	// ============================================
	fmt.Println("============================================")
	fmt.Printf("%s Docker not running - Performing full setup\n", SymbolRocket)
	fmt.Println("============================================")

	var err error
	var dockerCmd string

	// 1. 创建配置文件
	stepName := "create docker daemon config file"
	infoStep(stepName)
	err = createDockerDaemonConfigFile()
	infoStatus(stepName, mapErrorToStatus(err))
	if err != nil {
		os.Exit(1)
	}

	// 2. 准备dockerd命令
	stepName = "prepare dockerd cmd"
	infoStep(stepName)
	dockerCmd = prepareDockerdCmd()
	infoStatus(stepName, 0)

	// 3. 停止dockerd
	stepName = "stop docker daemon"
	infoStep(stepName)
	err = stopDockerd()
	infoStatus(stepName, mapErrorToStatus(err))

	// 4. 启动dockerd
	stepName = "start docker daemon"
	infoStep(stepName)
	err = startDockerd(dockerCmd)
	infoStatus(stepName, mapErrorToStatus(err))
	if err != nil {
		os.Exit(1)
	}

	// 5. 检查状态
	stepName = "check docker daemon status"
	infoStep(stepName)
	err = checkDockerDaemonStatus()
	infoStatus(stepName, mapErrorToStatus(err))
	if err != nil {
		os.Exit(1)
	}

	// 6. 取消开机启动
	stepName = "unregister dockerd on login"
	infoStep(stepName)
	err = unregisterDockerdOnLogin()
	infoStatus(stepName, mapErrorToStatus(err))

	// 7. 设置开机启动
	stepName = "start dockerd on boot"
	infoStep(stepName)
	err = startDockerdOnBoot(dockerCmd)
	infoStatus(stepName, mapErrorToStatus(err))

	// 8. 获取registry mirrors
	stepName = "get registry mirrors"
	infoStep(stepName)
	getRegistryMirrors()
	infoStatus(stepName, 0)

	fmt.Println("============================================")
	fmt.Printf("%s Setup completed successfully\n", SymbolSuccess)
	fmt.Println("============================================")
}

// 辅助函数：将error转换为状态码
func mapErrorToStatus(err error) int {
	if err == nil {
		return 0
	}
	return 1
}