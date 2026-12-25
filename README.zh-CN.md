# KTOS MCP 服务（`ktos-mcp`）

基于 Go 编写的 stdio [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) 服务，用于通过 USB 3.0 控制运行 KTOS 自制固件的 KC908 仪器。共提供 38 个结构化 MCP 工具，涵盖频谱分析、矢量信号分析（VSA）、软件 GPS L1 接收与轨迹、DRM30/DRM+ 数字广播解码、内置解调器 PCM/WAV 音频采集与遥测、接收机与信号源控制、实时仪器遥测、SD/SSTV 图片传输以及 `.kcapp` 沙盒应用管理，同时提供命令行诊断、KCApp 部署调试、内置解调音频实时拉流以及跨平台 Wireshark `extcap` 实时协议抓包模式（Wi-Fi、Bluetooth、Zigbee、LoRa）。

[English](README.md)

## 分支说明

- **`main`**：兼容**已发布** KTOS 固件的主线分支。日常使用与生产构建请使用此分支或对应 Release 标签。
- **`dev`**：面向**未发布** KTOS 固件的开发分支。该分支上的工具、命令行选项与协议支持可能在正式发布前发生变动。

## 运行环境与依赖

- **依赖项目 [kc908-sdk](https://github.com/Mfweb/kc908-sdk)**：`ktos-mcp` 不包含底层 USB 3.0 动态库，运行时动态加载由 **[kc908-sdk](https://github.com/Mfweb/kc908-sdk)** 提供的 `kcsdr.dll`（Windows）或 `libkcsdr.so`（Linux）。请先从 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 获取或编译对应架构的动态库，并放置在 `ktos-mcp` 同目录（或通过 `--sdk` 指定路径）。
- **Windows（`x64`）**：已安装 FTDI D3XX 驱动；将来自 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 的 64 位 `kcsdr.dll` 以及从 FTDI 官方获取的 64 位 `FTD3XX.dll`（>= 1.3.0.4，未随本仓库分发）放在 `ktos-mcp.exe` 同目录（或通过 `--sdk` 指定）。
- **Linux（`x86_64`、`aarch64`、`armv7l`/`armhf`、`i686`）**：已安装 `libusb-1.0`（`libusb-1.0-0`）并配置来自 [kc908-sdk](https://github.com/Mfweb/kc908-sdk) 的 FT601（`0403:601f`）udev 规则（`99-kc908-ft601.rules`）；将对应架构的 `libkcsdr.so` 放在 `ktos-mcp` 同目录（或通过 `--sdk` 指定）。
- **设备模式**：KC908 通过 USB 3.0 连接并切换至 **自制系统 → 远程 → MCP 模式**。

## 编译与测试

需要 Go 1.26 或更高版本（Linux 需启用 `CGO_ENABLED=1` 并安装 C 编译器以动态加载 `libkcsdr.so`）。

```powershell
# Windows（x64）：运行单元测试并编译可执行文件
go test ./...
go build -trimpath -o ktos-mcp.exe ./cmd/ktos-mcp
```

```sh
# Linux：运行单元测试并编译可执行文件
CGO_ENABLED=1 go test ./...
CGO_ENABLED=1 go build -trimpath -o ktos-mcp ./cmd/ktos-mcp
```

## MCP 客户端配置

将 `ktos-mcp` 与 `libkcsdr.so`（Windows 为 `ktos-mcp.exe`、`kcsdr.dll` 和 `FTD3XX.dll`）放在同一目录后，在支持本地 stdio MCP 的客户端中添加：

Windows：

```json
{
  "mcpServers": {
    "kc908": {
      "command": "C:/path/to/ktos-mcp.exe",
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
      "command": "/path/to/ktos-mcp",
      "args": []
    }
  }
}
```

若 `kcsdr.dll` / `libkcsdr.so` 位于其他目录，可通过 `--sdk <路径>` 指定；多台设备时可通过 `--device N` 选择 FT601 索引。服务在首次调用工具时延迟打开设备，USB 连接中断后会在下次请求时自动重连（不会自动重放失败的命令）。

## 命令行模式

除 stdio MCP 服务外，`ktos-mcp` 还支持直接命令行操作：

```sh
# 查询设备能力 JSON 后退出
ktos-mcp --command capabilities

# 上传 .kcapp、在设备沙盒中启动并实时输出 KC_CONSOLE 日志
ktos-mcp --app-upload sat_tracker.kcapp --app-run --app-tail

# 停止当前前台运行中的 KCApp
ktos-mcp --app-stop

# 录制 5 秒内置解调器音频（FM/AM/SSB/CW/数字语音/DRM/DTMB）为 WAV
ktos-mcp --demod-capture --demod-out fm.wav --demod-rate 32000 --demod-channels auto --duration-sec 5

# 将实时解调 PCM16LE 音频通过管道送给 ffplay 监听
ktos-mcp --demod-capture --demod-stdout --demod-rate 32000 --demod-channels stereo | ffplay -f s16le -ar 32000 -ac 2 -
```

## Wireshark 实时协议抓包（`extcap`）

`ktos-mcp` 同时作为跨平台 Wireshark `extcap` 插件和命令行抓包工具，通过 USB 3.0（`KTOS_PCAP`）将设备端协议分析器解调的帧实时封装为标准 PCAP / PCAPNG 流送入 Wireshark 或 `tshark`：

| 捕获接口 | 协议分析器 | 格式 | Wireshark DLT / LinkType |
| --- | --- | --- | --- |
| `kc908-auto` | 挂接设备当前打开的协议分析器 | 自动 | 自动探测 |
| `kc908-wifi` | Wi-Fi 802.11 DSSS/CCK + OFDM/HT20 | PCAP | `127` (`LINKTYPE_IEEE802_11_RADIOTAP`) |
| `kc908-bt` | 蓝牙 BLE 1M/2M/Coded + 经典 BR/EDR | PCAPNG（双接口） | `256` (`BLUETOOTH_LE_LL_WITH_PHDR`) / `255` (`BLUETOOTH_BREDR_BB`) |
| `kc908-zigbee` | Zigbee / IEEE 802.15.4 / Thread | PCAPNG | `283` (`LINKTYPE_IEEE802_15_4_TAP`) |
| `kc908-lora` | LoRa / LoRaWAN / Meshtastic | PCAP | `270` (`LINKTYPE_LORATAP`) |

### 安装到 Wireshark

1. 将 KC908 通过 USB 3.0 连接至电脑，并打开 **自制系统 → 远程 → MCP 模式**。
2. 将 `ktos-mcp` 及同架构 SDK 动态库放入 Wireshark 的 `extcap` 目录：
   - **Windows**：将 `ktos-mcp.exe`、`kcsdr.dll` 与 `FTD3XX.dll` 复制到个人 Extcap 目录（`%APPDATA%\Wireshark\extcap`）或全局目录 `C:\Program Files\Wireshark\extcap`。
   - **Linux**：将 `ktos-mcp` 与 `libkcsdr.so` 复制到 `~/.local/lib/wireshark/extcap/`（或将 `ktos-mcp` 软链接至该目录，同时保持 `libkcsdr.so` 位于实际可执行文件同目录），确保 `chmod +x ktos-mcp` 并已安装 `99-kc908-ft601.rules`。
3. 重启 Wireshark（或按 `F5` 刷新接口），接口列表中即出现 5 个 `KC908 ... Analyzer` 接口；点击左侧齿轮图标可配置信道、频段/区域、单信道锁定及退出行为，双击即可开始实时抓包。

### 命令行与 `tshark` 管道示例

```sh
# 列出 Wireshark extcap 接口
ktos-mcp --extcap-interfaces

# 实时管道送给 tshark 解析 Zigbee 信道 15
ktos-mcp --capture --extcap-interface=kc908-zigbee --channel=15 --lock-channel --stdout | tshark -i -

# 录制 30 秒 Wi-Fi 信道 6 流量为标准 .pcap 文件
ktos-mcp --capture --extcap-interface=kc908-wifi --channel=6 --lock-channel --duration-sec=30 --out wifi_ch6.pcap

# 挂接设备当前已运行的协议分析器并保存抓包
ktos-mcp --capture --extcap-interface=kc908-auto --out active.pcapng
```

## 提供的 MCP 工具（共 38 个）

| 分类 | 工具 |
| --- | --- |
| 能力发现与参数查询 | `instrument_capabilities`、`instrument_parameters`、`instrument_get` |
| 模式切换与参数配置 | `instrument_mode`、`spectrum_configure`、`receiver_configure`、`source_configure`、`instrument_configure` |
| 动作、频谱与遥测状态 | `instrument_action`、`spectrum_read`、`instrument_status` |
| 内置解调器输出 | `demod_status`、`demod_capture` |
| 矢量信号分析（VSA） | `vsa_configure`、`vsa_control`、`vsa_status`、`vsa_read` |
| 软件 GPS L1 | `gps_control`、`gps_status`、`gps_track` |
| DRM 数字广播（DRM30 / DRM+） | `drm_configure`、`drm_control`、`drm_status` |
| 界面交互、文本与频道 | `instrument_menu`、`instrument_input`、`instrument_text`、`receiver_channel` |
| SD / SSTV 图片传输 | `image_upload`、`image_download`、`image_remove`、`image_transfer_status` |
| KCApp 沙盒应用管理 | `app_list`、`app_scan`、`app_upload`、`app_remove`、`app_launch`、`app_stop`、`app_console` |

## 目录结构

```text
.
├── LICENSE              # MIT 许可证
├── go.mod / go.sum      # Go 模块定义与依赖校验
├── cmd/ktos-mcp/        # 命令行入口、解调音频拉流与 Wireshark extcap 实现
├── internal/
│   ├── device/          # 原生 SDK 桥接（Windows/Linux）、JSON RPC、PCAP 与解调流客户端
│   ├── transfer/        # 二进制 SD 图片与 .kcapp 传输客户端及校验逻辑
│   └── server/          # MCP 服务装配与全部 38 个 MCP 工具实现
└── resources/           # Windows 文件版本资源模板
```

## 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。
