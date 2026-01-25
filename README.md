# ArduLite-CLI

A lightweight command-line interface (CLI) tool for building, uploading, and monitoring **ArduLite framework** projects with ease. ArduLite-CLI simplifies the AVR microcontroller development workflow by automating the build process using AVR GCC toolchain, auto-detecting serial ports, and providing a colorful, user-friendly terminal experience.

**Note:** This tool is specifically designed for the **ArduLite framework version 1.4.0** and uses **AVR GCC (low-level compilation)**, not the standard Arduino IDE framework.

## Table of Contents

- [Features](#features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Commands](#commands)
- [Board Support](#board-support)
- [Usage Examples](#usage-examples)
- [Configuration](#configuration)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## Features

✨ **Key Features:**

- 🚀 **Fast Build System** - Compile ArduLite projects with `avr-gcc` and `avr-objcopy`
- 🔌 **Auto Port Detection** - Automatically find Arduino serial ports (prioritizes USB ports)
- 📦 **Multi-Board Support** - Support for Arduino UNO, Nano (ATmega328P-based boards)
- 🎨 **Colorful Output** - Beautiful terminal colors for better readability
- ⚡ **Flexible Baudrates** - Separate upload (115200) and monitor (9600) speeds
- 📋 **Project Templates** - Quickly scaffold new ArduLite projects with built-in core libraries
- 💻 **VS Code Integration** - Open projects directly in VS Code after initialization
- 📊 **Code Size Analysis** - Check compiled binary size and memory usage

## Installation

### Install Steps

1. **Download the Installer**
   - Download `ArduLite-CLI-Installer.exe` directly from:  
     **[https://github.com/ArduLite/ardulite-cli/releases/download/v1.0.0/ArduLite-CLI-Installer-fix.exe](https://github.com/ArduLite/ardulite-cli/releases/download/v1.0.0/ArduLite-CLI-Installer-fix.exe)**

2. **Run the Installer**
   ```bash
   ArduLite-CLI-Installer.exe
   ```
   The installer will automatically:
   - Create `C:\Program Files\ArduLite` directory
   - Copy `lite.exe` to the installation directory
   - Install AVR toolchain via Scoop (`avr-gcc`, `avrdude`)
   - Add ArduLite to system PATH
   
   ⚠️ **Note**: Restart your terminal/command prompt after installation

3. **Verify Installation**
   ```bash
   lite --help
   ```

## Quick Start

### Create a New Project

```bash
# Create a basic ArduLite UNO project
lite init my-blink-project

# Create ArduLite Nano project and open in VS Code
lite init my-nano-project nano --open

# Create ArduLite Nano (old bootloader) project
lite init my-nano-old-project nano-old
```

### Build and Upload

```bash
cd my-blink-project

# Build the project
lite build

# Upload to board (auto-detects port)
lite upload

# Monitor serial output
lite monitor

# Check code size
lite size
```

## Command Cheat Sheet

| Command | Purpose |
|---------|---------|
| `lite init <name>` | Create new ArduLite project (UNO by default) |
| `lite init <name> nano` | Create Nano project |
| `lite init <name> nano-old` | Create Nano (old bootloader) project |
| `lite init <name> <board> -o` | Create project and open in VS Code |
| `lite build` | Compile ArduLite sketch to binary |
| `lite upload` | Upload binary to board (auto-detect port) |
| `lite monitor` | Read serial monitor (9600 baud by default) |
| `lite size` | Show code size and memory usage |
| `lite port list` | List available serial ports |

## Commands

### `lite init`

Initialize a new ArduLite framework project with templates and board configuration.

**Syntax:**
```bash
lite init <project-name> [board-type] [open]
```

**Parameters:**
- `<project-name>` - Name of the project folder (required)
- `[board-type]` - Target board: `uno`, `nano`, `nano-old` (default: `uno`)
- `[open]` - Open in VS Code: `open`, `--open`, or `-o` (optional)

**Examples:**
```bash
lite init blink-uno
lite init blink-nano nano
lite init blink-nano-old nano-old -o
```

**Output Structure:**
```
my-project/
├── src/
│   └── main.cpp          # Your ArduLite sketch
├── lib/                  # External libraries
├── core/                 # ArduLite framework v1.4.0
├── lite.json             # Project configuration
└── README.md             # Project documentation
```

---

### `lite build`

Compile your ArduLite sketch into binary format (ELF and HEX) using AVR GCC.

**Syntax:**
```bash
lite build
```

**What it does:**
1. Compiles C++ code with `avr-gcc` (low-level AVR compilation)
2. Links with ArduLite framework libraries
3. Generates ELF file (`build/app.elf`)
4. Converts to HEX format (`build/app.hex`)

**Example:**
```bash
cd my-project
lite build
```

---

### `lite upload`

Upload the compiled binary to your AVR board via serial connection.

**Syntax:**
```bash
lite upload
```

**Features:**
- Auto-detects connected board ports
- Prioritizes USB ports (CH340, FT232, etc.)
- Tries multiple ports automatically
- Uses board-specific configuration from `lite.json`

**Example:**
```bash
lite upload
```

---

### `lite monitor`

Read serial monitor output from your board in real-time.

**Syntax:**
```bash
lite monitor
```

**Features:**
- Auto-detects board serial port
- Uses board-specific baud rate (default: 9600)
- Press `Ctrl+C` to exit

**Example:**
```bash
lite monitor
```

---

### `lite size`

Display binary size information and memory usage.

**Syntax:**
```bash
lite size
```

**Output Example:**
```
   text    data     bss     dec     hex filename
    796       0       0     796     31c build/app.elf
```

---

### `lite port list`

List all available serial ports on your system.

**Syntax:**
```bash
lite port list
```

**Output Example:**
```
[OK] Available ports:
  1. COM6
  2. COM5
```

## Board Support

### Arduino UNO (ATmega328P)

- **Board ID:** `ardulite:avr:uno`
- **MCU:** ATmega328P
- **Upload Baud:** 115200
- **Monitor Baud:** 9600
- **Bootloader:** Standard Arduino bootloader

```bash
lite init project-uno
lite init project-uno uno
```

### Arduino Nano (New Bootloader)

- **Board ID:** `ardulite:avr:nano`
- **MCU:** ATmega328P
- **Upload Baud:** 115200
- **Monitor Baud:** 9600
- **Compatible:** CH340, FT232 USB adapters (from ~2020)

```bash
lite init project-nano nano
lite init project-nano nano -o
```

### Arduino Nano (Old Bootloader)

- **Board ID:** `ardulite:avr:nano:cpu=atmega328old`
- **MCU:** ATmega328P
- **Upload Baud:** 57600 ⚠️ (Slower)
- **Monitor Baud:** 9600
- **Compatible:** Older Nano boards with 16MHz resonator

```bash
lite init project-old nano-old
lite init project-old nano-old --open
```

## Usage Examples

### Example 1: LED Blink Project (UNO with ArduLite)

```bash
# Create project
lite init blink-uno

# Build with AVR GCC
cd blink-uno
lite build

# Upload to board
lite upload

# Monitor output
lite monitor
```

### Example 2: Multiple Boards Workflow

```bash
# Create projects for different boards
lite init device-uno uno
lite init device-nano nano -o
lite init device-legacy nano-old

# Build all with AVR GCC
cd device-uno && lite build && cd ..
cd device-nano && lite build && cd ..
cd device-legacy && lite build && cd ..

# Upload to respective boards (auto-detect ports)
cd device-uno && lite upload
cd device-nano && lite upload
cd device-legacy && lite upload
```

### Example 3: With Custom Serial Port

If auto-detection fails, manually specify port in `lite.json`:

```json
{
  "board": "ardulite:avr:uno",
  "mcu": "atmega328p",
  "port": "COM6",
  "baud": 115200,
  "baudMonitor": 9600,
  "programmer": "arduino",
  "source": "src/main.cpp"
}
```

## Configuration

### lite.json

Each ArduLite project contains a `lite.json` configuration file:

```json
{
  "board": "ardulite:avr:uno",
  "mcu": "atmega328p",
  "port": "",
  "baud": 115200,
  "baudMonitor": 9600,
  "programmer": "arduino",
  "source": "src/main.cpp"
}
```

**Configuration Fields:**

| Field | Purpose | Example |
|-------|---------|---------|
| `board` | ArduLite board identifier | `ardulite:avr:uno` |
| `mcu` | Microcontroller unit | `atmega328p` |
| `port` | Serial port (auto-detect if empty) | `COM6` or `/dev/ttyUSB0` |
| `baud` | Upload baud rate | `115200` |
| `baudMonitor` | Monitor baud rate | `9600` |
| `programmer` | Upload method | `arduino` |
| `source` | Main source file | `src/main.cpp` |

### Metadata in Source Code

You can also specify configuration directly in your sketch using comments:

```cpp
// LITE: baud=115200, mcu=atmega328p

#include "ArduLite.h"

int main() {
    // Your ArduLite code here
    return 0;
}
```

Supported metadata keys:
- `baud` - Upload baud rate
- `mcu` - Microcontroller unit
- `port` - Serial port
- `programmer` - Programmer type

## Troubleshooting

### "No board detected"

**Problem:** ArduLite-CLI cannot find your board.

**Solutions:**
1. Check USB cable connection
2. Install CH340 drivers (for clones with CH340 chip):
   ```bash
   scoop install ch340-driver
   ```
3. Manually specify port in `lite.json`:
   ```json
   {
     "port": "COM6"
   }
   ```
4. List available ports:
   ```bash
   lite port list
   ```

### "Could not query ports via PowerShell"

**Problem:** Port detection failed.

**Solution:** This is normal on some systems. ArduLite-CLI will fall back to manual detection (COM3-COM20). If your board is on a different port:
1. Check Device Manager for the correct port
2. Update `lite.json` with the correct port
3. Or specify port at upload time (in future versions)

### Upload fails on wrong baudrate

**Problem:** "Programmer is not responding"

**Solutions:**
1. Verify correct board type:
   - Old Nano should use `nano-old` (57600 baud)
   - New Nano should use `nano` (115200 baud)
2. Check with `lite port list`
3. Try manual upload:
   ```bash
   avrdude -p atmega328p -c arduino -P COM6 -b 115200 -D -U flash:w:build/app.hex:i
   ```

### VS Code doesn't open

**Problem:** "Could not open VS Code"

**Solution:**
1. Ensure VS Code is installed and in PATH:
   ```bash
   code --version
   ```
2. If not installed via PATH, install VS Code command line tools:
   - Open VS Code
   - Press `Ctrl+Shift+P`
   - Type "Shell Command: Install 'code' command in PATH"
3. Alternatively, open manually:
   ```bash
   code .
   ```

### Build fails with "file not found"

**Problem:** Missing ArduLite framework files.

**Solution:** Ensure the `core/` folder has all header files:
```bash
ls core/
# Should show: ArduLite.h, ArduLiteDigital.h, ArduLitePWM.h, etc.
```

If files are missing:
1. Delete the project folder
2. Reinitialize: `lite init my-project`

## Troubleshooting by OS

### Windows

- **Scoop not found:** Install from [scoop.sh](https://scoop.sh)
- **PowerShell access issues:** Run installer as Administrator
- **PATH not updated:** Restart Command Prompt/PowerShell after installation

### Serial Port Issues

Common port names:
- **Windows:** `COM3`, `COM4`, `COM5` (check Device Manager)
- **Auto-detect:** Leave `port` empty in `lite.json`
- **USB Adapters:** May appear as different port numbers after reboot

## Project Structure

```
my-project/
├── src/
│   └── main.cpp                # Your ArduLite sketch (entry point)
├── lib/                        # Third-party libraries (optional)
├── core/                       # ArduLite Framework v1.4.0 (DO NOT EDIT)
│   ├── ArduLite.h
│   ├── ArduLiteDigital.cpp/h
│   ├── ArduLitePWM.cpp/h
│   ├── ArduLiteAnalog.cpp/h
│   ├── ArduLiteUART.h
│   └── ... (other framework modules)
├── build/                      # Compiled output (auto-generated)
│   ├── app.elf                # Compiled binary
│   └── app.hex                # Hex format for upload
├── lite.json                   # Project configuration
└── README.md                   # Project documentation
```

## System Requirements

| Component | Requirement |
|-----------|-------------|
| **OS** | Windows 10/11 |
| **Architecture** | x86-64 |
| **RAM** | 512 MB minimum |
| **Disk Space** | ~500 MB (including toolchain) |
| **Internet** | Required for installation |
| **Administrator** | Required for installation only |

## Dependencies

ArduLite-CLI automatically installs:

- **avr-gcc** - C/C++ compiler for AVR (low-level compilation)
- **avr-objcopy** - Binary converter
- **avr-size** - Binary size analyzer
- **avrdude** - Upload tool for AVR microcontrollers
- **ch340-driver** (optional) - For CH340 USB chips

All installed via Scoop package manager.

## Tips & Best Practices

### 1. Keep Your Project Organized

```
├── src/main.cpp              # Main ArduLite sketch
├── src/helper.cpp            # Helper functions
├── src/helper.h
└── lib/MyLibrary/            # Custom libraries
```

### 2. Use Meaningful Variable Names

```cpp
// Good
int ledPin = 13;
int delayMs = 1000;

// Avoid
int a = 13;
int b = 1000;
```

### 3. Monitor Serial Output

```cpp
// In your ArduLite sketch
#include "ArduLite.h"

int main() {
    UART::begin(9600);
    UART::println("System started!");
    return 0;
}

// Then run:
// lite monitor
```

### 4. Check Memory Usage

```bash
lite size
```

ATmega328P has only 2KB RAM - be careful with large arrays!

### 5. Version Control

```bash
# .gitignore
build/
*.o
*.a
```

## Keyboard Shortcuts

**In Monitor:**
- `Ctrl+C` - Exit monitor

**General:**
- `Ctrl+Shift+P` (VS Code) - Open command palette

## Future Enhancements

Planned features:
- Linux and macOS support
- Additional board presets (Mega, Pro Mini, etc.)
- Custom compiler flags
- Debugging support
- Library package manager
- Web-based IDE

## Contributing

Found a bug? Have a feature request? Please open an issue on GitHub.

## License

ArduLite-CLI is open source and available under the MIT License.

## Support & Community

- **Issues:** Report bugs on GitHub
- **Documentation:** See README and inline code comments
- **Examples:** Check the `examples/` folder

## Frequently Asked Questions

**Q: Is ArduLite the same as Arduino IDE?**
A: No, ArduLite is a lightweight framework alternative that uses AVR GCC for low-level compilation, while Arduino IDE uses its own framework and build system.

**Q: Does ArduLite support Arduino Mega?**
A: Currently supports UNO and Nano (ATmega328P). Mega support coming soon.

**Q: What if my board is not listed?**
A: You can manually edit `lite.json` with the correct MCU and configuration for your board.

**Q: Can I use ArduLite-CLI on Linux/Mac?**
A: Currently Windows-only, but cross-platform support is planned.

**Q: How do I uninstall ArduLite-CLI?**
A: Use Scoop:
```bash
scoop uninstall avr-gcc avrdude
# Then manually delete C:\Program Files\ArduLite
```

---

**Made with ❤️ for AVR microcontroller enthusiasts**

Version: 1.0.0  

Last Updated: January 2026
