# KTOS MCP Server (`ktos-mcp`)

Go stdio [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for controlling a KC908 running KTOS custom firmware over USB 3.0. It exposes 38 structured MCP tools for spectrum analysis, vector signal analysis (VSA), software GPS L1 reception/tracking, DRM30/DRM+ digital broadcast decoding, built-in demodulator PCM/WAV audio capture & telemetry, receiver & signal-source control, live telemetry, SSTV/SD image transfer, and sandboxed `.kcapp` deployment/debugging, plus one-shot CLI flags for diagnostics/app development/demod streaming and a built-in Wireshark `extcap` live protocol capture mode (Wi-Fi, Bluetooth, Zigbee, LoRa).

[简体中文](README.zh-CN.md)

## Prerequisites

- **KTOS Host SDK ([kc908-sdk](https://github.com/Mfweb/kc908-sdk))**: `ktos-mcp` does not bundle the native USB 3.0 shared library. At runtime it dynamically loads `kcsdr.dll` (Windows) or `libkcsdr.so` (Linux) from **[https://github.com/Mfweb/kc908-sdk](https://github.com/Mfweb/kc908-sdk)** — download a matching-architecture build from its Releases/CI artifacts (or build it from source) and place it next to `ktos-mcp` (or pass its path via `--sdk`).
- **Windows x64**: FTDI D3XX driver installed; 64-bit `kcsdr.dll` (from [kc908-sdk](https://github.com/Mfweb/kc908-sdk)) and official 64-bit `FTD3XX.dll` (>= 1.3.0.4, obtained from FTDI; not bundled) placed alongside `ktos-mcp.exe` (or passed via `--sdk`)
- **Linux (`x86_64`, `aarch64`, `armv7l`/`armhf`, `i686`)**: `libusb-1.0` (`libusb-1.0-0`) installed and the `99-kc908-ft601.rules` udev rule (from [kc908-sdk](https://github.com/Mfweb/kc908-sdk)) configured for FT601 (`0403:601f`); matching-architecture `libkcsdr.so` (from [kc908-sdk](https://github.com/Mfweb/kc908-sdk)) placed alongside `ktos-mcp` (or passed via `--sdk`)
- KC908 switched to **Custom System → Remote → MCP Mode**

## Building and Testing

Requires Go 1.26+ (and a C compiler with `CGO_ENABLED=1` on Linux to enable dynamic loading of `libkcsdr.so`).

```powershell
# Windows: run unit tests and build x64 binary
go test ./...
go build -trimpath -o ktos-mcp.exe ./cmd/ktos-mcp
```

```sh
# Linux: run unit tests (optionally set KTOS_TEST_SDK=<path/to/tests/libkcsdr.so>) and build binary
CGO_ENABLED=1 go test ./...
CGO_ENABLED=1 go build -trimpath -o ktos-mcp ./cmd/ktos-mcp
```

## MCP Client Configuration

Place `ktos-mcp` and `libkcsdr.so` (or on Windows `ktos-mcp.exe`, `kcsdr.dll`, and `FTD3XX.dll`) in the same directory and add the server to your MCP client configuration:

Windows:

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

Linux:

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

Use `--sdk <path>` if `kcsdr.dll` / `libkcsdr.so` resides in a different directory, and `--device N` to select a non-default FT601 index. The device handle is opened lazily on the first tool call.

## CLI Utilities

In addition to stdio MCP mode, `ktos-mcp.exe` supports direct CLI sub-modes:

```powershell
# Print device capabilities JSON and exit
ktos-mcp.exe --command capabilities

# Upload a .kcapp module, launch it in the sandbox, and stream KC_CONSOLE output
ktos-mcp.exe -app-upload sat_tracker.kcapp -app-run -app-tail

# Stop the foreground KCApp
ktos-mcp.exe -app-stop

# Capture 5 seconds of built-in demodulator audio (FM/AM/SSB/CW/digital/DRM/DTMB) to WAV
ktos-mcp.exe --demod-capture --demod-out fm.wav --demod-rate 32000 --demod-channels auto --duration-sec 5

# Pipe live demodulator PCM16LE audio to ffplay
ktos-mcp.exe --demod-capture --demod-stdout --demod-rate 32000 --demod-channels stereo | ffplay -f s16le -ar 32000 -ac 2 -
```

## Wireshark Extcap & Live Packet Capture

`ktos-mcp` also acts as a cross-platform Wireshark `extcap` plugin and CLI packet capture tool, streaming live PCAP/PCAPNG frames from the device's hardware-accelerated protocol analyzers over USB3 (`KTOS_PCAP`):

| Capture Interface | Protocol Analyzer | Format | Wireshark DLT / LinkType |
| --- | --- | --- | --- |
| `kc908-auto` | Attach active on-device analyzer | Auto | Auto-detected |
| `kc908-wifi` | Wi-Fi 802.11 DSSS/CCK + OFDM/HT20 | PCAP | `127` (`LINKTYPE_IEEE802_11_RADIOTAP`) |
| `kc908-bt` | Bluetooth BLE 1M/2M/Coded + BR/EDR | PCAPNG (dual IDB) | `256` (`BLUETOOTH_LE_LL_WITH_PHDR`) / `255` (`BLUETOOTH_BREDR_BB`) |
| `kc908-zigbee` | Zigbee / IEEE 802.15.4 / Thread | PCAPNG | `283` (`LINKTYPE_IEEE802_15_4_TAP`) |
| `kc908-lora` | LoRa / LoRaWAN / Meshtastic | PCAP | `270` (`LINKTYPE_LORATAP`) |

### Installing into Wireshark

1. Switch the KC908 to **Custom System → Remote → MCP Mode** over USB3.
2. Copy `ktos-mcp` and the matching-architecture SDK library into Wireshark's `extcap` folder:
   - **Windows**: Copy `ktos-mcp.exe`, `kcsdr.dll`, and `FTD3XX.dll` into your Personal Extcap path (`%APPDATA%\Wireshark\extcap`) or global `C:\Program Files\Wireshark\extcap`.
   - **Linux**: Copy `ktos-mcp` and `libkcsdr.so` into `~/.local/lib/wireshark/extcap/` (or symlink `ktos-mcp` there while keeping `libkcsdr.so` beside the real binary), ensure `chmod +x ktos-mcp`, and install `99-kc908-ft601.rules`.
3. Restart Wireshark (or press `F5` to refresh interfaces). Five `KC908 ... Analyzer` interfaces appear; click the gear icon to configure channel, band/region, channel lock, and exit behavior, or double-click to start capturing.

### CLI & `tshark` Pipe Examples

```sh
# List Wireshark extcap interfaces
./ktos-mcp --extcap-interfaces

# Stream live Zigbee channel 15 frames directly into tshark
./ktos-mcp --capture --extcap-interface=kc908-zigbee --channel=15 --lock-channel --stdout | tshark -i -

# Capture 30 seconds of Wi-Fi channel 6 traffic to a standard .pcap file
./ktos-mcp --capture --extcap-interface=kc908-wifi --channel=6 --lock-channel --duration-sec=30 --out wifi_ch6.pcap

# Attach to whichever protocol analyzer is already running on the device
./ktos-mcp --capture --extcap-interface=kc908-auto --out active.pcapng
```

## Available MCP Tools (38)

| Category | Tools |
| --- | --- |
| Discovery & parameters | `instrument_capabilities`, `instrument_parameters`, `instrument_get` |
| Mode & configuration | `instrument_mode`, `spectrum_configure`, `receiver_configure`, `source_configure`, `instrument_configure` |
| Actions, spectrum & status | `instrument_action`, `spectrum_read`, `instrument_status` |
| Built-in demodulator output | `demod_status`, `demod_capture` |
| Vector signal analysis (VSA) | `vsa_configure`, `vsa_control`, `vsa_status`, `vsa_read` |
| Software GPS L1 | `gps_control`, `gps_status`, `gps_track` |
| Digital Radio Mondiale (DRM) | `drm_configure`, `drm_control`, `drm_status` |
| UI, text & channels | `instrument_menu`, `instrument_input`, `instrument_text`, `receiver_channel` |
| SD / SSTV image transfer | `image_upload`, `image_download`, `image_remove`, `image_transfer_status` |
| KCApp sandbox management | `app_list`, `app_scan`, `app_upload`, `app_remove`, `app_launch`, `app_stop`, `app_console` |

## Repository Layout

```text
.
├── LICENSE                          # MIT License
├── go.mod / go.sum                  # Go module definition
├── cmd/
│   └── ktos-mcp/
│       ├── main.go                  # Entry point, CLI flags, and KCApp console tailer
│       ├── demod_cli.go             # CLI demodulator PCM/WAV capture and streaming mode
│       ├── demod_cli_test.go        # Demodulator CLI unit tests
│       ├── extcap.go                # Wireshark extcap & CLI PCAP/PCAPNG capture mode
│       ├── extcap_sink_*.go         # Platform FIFO / named pipe / file capture sinks
│       ├── extcap_test.go           # Extcap CLI and packet streaming unit tests
│       ├── signals_*.go             # Platform shutdown signal list (SIGINT / SIGTERM)
│       └── version.go               # Server and binary version constant
├── internal/
│   ├── device/
│   │   ├── device.go                # Device interfaces, thread-safe wrapper, JSON envelope & parameter codec
│   │   ├── demod.go                 # Built-in demodulator PCM/telemetry types and helper interface
│   │   ├── demod_test.go            # Demodulator helper unit tests
│   │   ├── pcap.go                  # PCAP/PCAPNG streaming types and helper interface
│   │   ├── pcap_test.go             # PCAP helper unit tests
│   │   ├── native_windows.go        # Windows amd64 kcsdr.dll syscall bridge
│   │   ├── native_linux.go          # Linux cgo dlopen/dlsym libkcsdr.so bridge
│   │   ├── native_linux_test.go     # Linux native SDK load and integration tests
│   │   ├── native_other.go          # Stub for other platforms or CGO_ENABLED=0 builds
│   │   └── device_test.go           # Envelope and parameter validation tests
│   ├── transfer/
│   │   ├── client.go                # Binary KIMG packet framing and error mapping
│   │   ├── images.go                # Synchronous image upload/download, file save, BMP preview
│   │   ├── jobs.go                  # Background upload job tracking and cancellation
│   │   ├── apps.go                  # WebAssembly v1 validation and .kcapp transfer
│   │   └── *_test.go                # Transfer protocol, job, and Wasm validation tests
│   └── server/
│       ├── server.go                # MCP server wiring and instrument control tools
│       ├── tools_demod.go           # Built-in demodulator status & PCM/WAV capture MCP tools
│       ├── tools_demod_test.go      # Built-in demodulator MCP tool unit tests
│       ├── tools_vsa.go             # Vector signal analysis (VSA) MCP tools
│       ├── tools_gps.go             # Software GPS L1 MCP tools
│       ├── tools_drm.go             # DRM30 / DRM+ digital broadcast MCP tools
│       ├── tools_image.go           # SD / SSTV image MCP tools
│       ├── tools_app.go             # KCApp sandbox MCP tools
│       └── server_test.go           # In-memory end-to-end MCP tool tests
└── resources/
    └── version.rc.in                # Windows VERSIONINFO resource template
```

## License

This project is licensed under the [MIT License](LICENSE).
