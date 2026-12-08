# KTOS MCP 服务（`ktos-mcp`）

基于 Go 编写的 stdio [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) 服务，用于通过 USB 3.0 控制运行 KTOS 自制固件的 KC908 仪器。共提供 38 个结构化 MCP 工具，涵盖频谱仪、调制分析（VSA）、软件 GPS L1 接收与轨迹、DRM30/DRM+ 数字广播解码、内置解调器 PCM/WAV 音频采集与遥测、接收机、信号源、实时遥测、SD/SSTV 图片传输以及 `.kcapp` 沙盒应用部署与调试，同时支持命令行诊断、KCApp 一键调试、内置解调音频实时拉流以及内置跨平台 Wireshark `extcap` 实时协议抓包模式（Wi-Fi、Bluetooth、Zigbee、LoRa）。

[English](README.md)

## 运行环境与依赖

- **依赖项目 [kc908-sdk](https://github.com/Mfweb/kc908-sdk)**：`ktos-mcp` 本身不包含底层 USB 3.0 动态库，运行时需动态加载由 **[https://github.com/Mfweb/kc908-sdk](https://github.com/Mfweb/kc908-sdk)** 提供的 `kcsdr.dll`（Windows）或 `libkcsdr.so`（Linux）。请先从 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 获取（或自行编译）与当前操作系统及 CPU 架构匹配的动态库，并放在 `ktos-mcp` 同目录（或通过 `--sdk` 指定路径）。
- **Windows x64**：已安装 FTDI D3XX 驱动；将来自 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 的 64 位 `kcsdr.dll` 以及从 FTDI 官方获取的 64 位 `FTD3XX.dll`（1.3.0.4 或更新版本，本仓库与构建产物均不包含该厂商文件）放在 `ktos-mcp.exe` 同目录（或通过 `--sdk` 指定）
- **Linux（`x86_64`、`aarch64`、`armv7l`/`armhf`、`i686`）**：系统已安装 `libusb-1.0`（`libusb-1.0-0`）并配置来自 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 的 FT601（`0403:601f`）udev 规则（`99-kc908-ft601.rules`）；将对应架构的 `libkcsdr.so`（来自 [kc908-sdk](https://github.com/Mfweb/kc908-sdk)）放在 `ktos-mcp` 同目录（或通过 `--sdk` 指定）
- 设备端开启 **自制系统 → 远程 → MCP 模式**

## 编译与测试

需要 Go 1.26 或更高版本（Linux 实机传输需启用 `CGO_ENABLED=1` 与 C 编译器以动态加载 `libkcsdr.so`）。

```powershell
# Windows：运行离线单元测试并编译 x64 可执行文件
go test ./...
go build -trimpath -o ktos-mcp.exe ./cmd/ktos-mcp
```

```sh
# Linux：运行单元测试（可选设置 KTOS_TEST_SDK=<tests/libkcsdr.so 路径>）并编译可执行文件
CGO_ENABLED=1 go test ./...
CGO_ENABLED=1 go build -trimpath -o ktos-mcp ./cmd/ktos-mcp
```

## MCP 客户端配置

将 `ktos-mcp` 与 `libkcsdr.so`（Windows 为 `ktos-mcp.exe`、`kcsdr.dll`、`FTD3XX.dll`）放在同一目录后，在支持本地 stdio MCP 的 AI 客户端中添加：

Windows：

```json
{
  "mcpServers": {
    "kc908": {
      "command": "C:/KTOS/x64/ktos-mcp.exe",
      "args": []
    }
  }
}
```

Linux：

```json
{
  "mcpServers": {
    "kc908": {
      "command": "/opt/ktos/linux-x64/ktos-mcp",
      "args": []
    }
  }
}
```

若 `kcsdr.dll` / `libkcsdr.so` 位于其他路径，可通过 `--sdk <路径>` 指定；多台设备时可通过 `--device N` 选择 FT601 索引。服务在首次调用工具时自动打开设备，连接中断后下次调用会自动重连，但不会重放失败的写入命令。

## 命令行工具模式

除 stdio MCP 服务外，还支持单次诊断与 KCApp 开发调试命令：

```powershell
# 查询设备能力 JSON 后退出
ktos-mcp.exe --command capabilities

# 上传 .kcapp、在设备沙盒启动并实时输出 KC_CONSOLE 调试日志
ktos-mcp.exe -app-upload sat_tracker.kcapp -app-run -app-tail

# 停止当前前台运行中的 KCApp
ktos-mcp.exe -app-stop

# 录制 5 秒当前内置解调器音频（FM/AM/SSB/CW/数字语音/DRM/DTMB）为 WAV
ktos-mcp.exe --demod-capture --demod-out fm.wav --demod-rate 32000 --demod-channels auto --duration-sec 5

# 将实时解调 PCM16LE 音频管道送给 ffplay 监听
ktos-mcp.exe --demod-capture --demod-stdout --demod-rate 32000 --demod-channels stereo | ffplay -f s16le -ar 32000 -ac 2 -
```

## Wireshark 实时协议抓包（`extcap` 模式）

`ktos-mcp` 内置跨平台 **Wireshark `extcap` 插件与命令行抓包模式**，通过 KTOS Host SDK 经 USB3（`KTOS_PCAP`）将设备端 4 个硬件加速协议分析器解调出的帧实时封装为标准 PCAP / PCAPNG 字节流送入 Wireshark 或 `tshark`：

| Wireshark 捕获接口 | 协议分析器 | 封装格式 | Wireshark DLT / LinkType |
| --- | --- | --- | --- |
| `kc908-auto` | 自动挂接设备当前打开的协议分析器 | 自动匹配 | 自动探测 |
| `kc908-wifi` | Wi-Fi 802.11 DSSS/CCK + OFDM/HT20 | PCAP | `127` (`LINKTYPE_IEEE802_11_RADIOTAP`) |
| `kc908-bt` | 蓝牙 BLE 1M/2M/Coded + 经典 BR/EDR | PCAPNG（双接口） | `256` (`BLUETOOTH_LE_LL_WITH_PHDR`) / `255` (`BLUETOOTH_BREDR_BB`) |
| `kc908-zigbee` | Zigbee / IEEE 802.15.4 / Thread | PCAPNG | `283` (`LINKTYPE_IEEE802_15_4_TAP`) |
| `kc908-lora` | LoRa / LoRaWAN / Meshtastic | PCAP | `270` (`LINKTYPE_LORATAP`) |

### 安装到 Wireshark

1. 在 KC908 上打开 **自制系统 → 远程 → MCP 模式**（确保 USB3 线缆已连接到 PC）。
2. 将 `ktos-mcp` 与同架构 SDK 动态库安装到 Wireshark 的 `extcap` 目录：
   - **Windows**：将 `ktos-mcp.exe`、`kcsdr.dll` 和 `FTD3XX.dll` 一并复制到个人 Extcap 路径（通常为 `%APPDATA%\Wireshark\extcap`）或全局 `C:\Program Files\Wireshark\extcap`。
   - **Linux**：将 `ktos-mcp` 与 `libkcsdr.so` 复制到 `~/.local/lib/wireshark/extcap/`（或将 `ktos-mcp` 软链接到该目录，并保持 `libkcsdr.so` 与 `ktos-mcp` 位于同一实际目录）；确保 `chmod +x ktos-mcp` 并已安装 `99-kc908-ft601.rules`。
3. 重启 Wireshark（或按 `F5` 刷新接口），接口列表中即出现 5 个 `KC908 ... Analyzer` 接口；点击左侧齿轮图标可配置信道、频段/区域、单信道锁定及退出行为，双击即可实时抓包解码。

### 命令行 / `tshark` 实时管道用法

```sh
# 列出 Wireshark extcap 接口
./ktos-mcp --extcap-interfaces

# 直接管道送给 tshark 实时解析 Zigbee 信道 15
./ktos-mcp --capture --extcap-interface=kc908-zigbee --channel=15 --lock-channel --stdout | tshark -i -

# 直接保存实时 Wi-Fi 抓包为标准 .pcap 文件（持续 30 秒）
./ktos-mcp --capture --extcap-interface=kc908-wifi --channel=6 --lock-channel --duration-sec=30 --out wifi_ch6.pcap

# 无缝挂接设备屏幕上已经打开的协议分析器（零 FPGA 切换中断）
./ktos-mcp --capture --extcap-interface=kc908-auto --out active.pcapng
```

## 提供的 MCP 工具（共 38 个）

| 分类 | 工具 |
| --- | --- |
| 能力发现与参数查询 | `instrument_capabilities`、`instrument_parameters`、`instrument_get` |
| 模式切换与参数配置 | `instrument_mode`、`spectrum_configure`、`receiver_configure`、`source_configure`、`instrument_configure` |
| 动作、频谱与遥测状态 | `instrument_action`、`spectrum_read`、`instrument_status` |
| 内置解调器音频与遥测 | `demod_status`、`demod_capture` |
| 调制分析（VSA） | `vsa_configure`、`vsa_control`、`vsa_status`、`vsa_read` |
| 软件 GPS L1 | `gps_control`、`gps_status`、`gps_track` |
| DRM 数字广播（DRM30 / DRM+） | `drm_configure`、`drm_control`、`drm_status` |
| 界面交互、文本与频道 | `instrument_menu`、`instrument_input`、`instrument_text`、`receiver_channel` |
| SD / SSTV 图片传输 | `image_upload`、`image_download`、`image_remove`、`image_transfer_status` |
| KCApp 沙盒应用管理 | `app_list`、`app_scan`、`app_upload`、`app_remove`、`app_launch`、`app_stop`、`app_console` |

## 目录结构

```text
.
├── LICENSE                          # MIT 许可证
├── go.mod / go.sum                  # Go 模块与依赖校验
├── cmd/
│   └── ktos-mcp/
│       ├── main.go                  # 程序入口、CLI 参数与 KCApp 控制台日志拉取
│       ├── demod_cli.go             # 命令行内置解调器 PCM/WAV 录制与流式输出模式
│       ├── demod_cli_test.go        # 解调器 CLI 单元测试
│       ├── extcap.go                # Wireshark extcap 与命令行 PCAP/PCAPNG 抓包模式
│       ├── extcap_sink_*.go         # 平台 FIFO / 命名管道 / 文件输出适配
│       ├── extcap_test.go           # extcap 命令行与抓包流单元测试
│       ├── signals_*.go             # 平台优雅退出信号列表（SIGINT / SIGTERM）
│       └── version.go               # 服务与二进制版本号常量
├── internal/
│   ├── device/
│   │   ├── device.go                # 设备接口、线程安全封装、JSON 响应与参数编解码
│   │   ├── demod.go                 # 内置解调器 PCM/遥测流类型与接口定义
│   │   ├── demod_test.go            # 内置解调器接口单元测试
│   │   ├── pcap.go                  # PCAP/PCAPNG 抓包流类型与接口定义
│   │   ├── pcap_test.go             # PCAP 抓包接口单元测试
│   │   ├── native_windows.go        # Windows amd64 kcsdr.dll 动态调用桥接
│   │   ├── native_linux.go          # Linux cgo dlopen/dlsym libkcsdr.so 动态调用桥接
│   │   ├── native_linux_test.go     # Linux 原生 SDK 加载与集成测试
│   │   ├── native_other.go          # 其他平台或 CGO_ENABLED=0 构建占位实现
│   │   └── device_test.go           # 响应解码与参数校验单元测试
│   ├── transfer/
│   │   ├── client.go                # 二进制 KIMG 传输协议封装与错误映射
│   │   ├── images.go                # 同步图片上传/下载、落盘与 BMP 预览转码
│   │   ├── jobs.go                  # 大图后台上传任务状态管理与取消
│   │   ├── apps.go                  # WebAssembly v1 结构校验与 .kcapp 传输
│   │   └── *_test.go                # 图片/任务/Wasm 校验单元测试
│   └── server/
│       ├── server.go                # MCP 服务初始化与仪器控制工具注册
│       ├── tools_demod.go           # 内置解调器状态查询与 PCM/WAV 采集 MCP 工具
│       ├── tools_demod_test.go      # 内置解调器 MCP 工具单元测试
│       ├── tools_vsa.go             # 调制分析（VSA）MCP 工具
│       ├── tools_gps.go             # 软件 GPS L1 MCP 工具
│       ├── tools_drm.go             # DRM30 / DRM+ 数字广播 MCP 工具
│       ├── tools_image.go           # SD / SSTV 图片传输 MCP 工具
│       ├── tools_app.go             # KCApp 沙盒管理 MCP 工具
│       └── server_test.go           # 基于内存传输的 38 项 MCP 工具端到端测试
└── resources/
    └── version.rc.in                # Windows 文件版本资源模板
```

## 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。
