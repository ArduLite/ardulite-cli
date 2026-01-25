# ArduLite Project

This is an Arduino project created with ArduLite CLI.

## Quick Start

Edit `src/main.cpp` and add your code. The ArduLite library is already included!

```cpp
// LITE: baud=115200
#include "ArduLite.h"

int main() {
    Digital led(13, OUT);
    while (true) {
        led.toggle();
        wait(500);
    }
}
```

## Commands

### Building

```bash
lite build
```

### Uploading

```bash
lite upload
```

The port will be auto-detected. If you want to specify a port manually, edit `lite.json` and set the `port` field (e.g., `"port": "COM3"` on Windows or `"port": "/dev/ttyUSB0"` on Linux).

### Serial Monitor

```bash
lite monitor
```

Monitor serial output from your Arduino device. Port and baud rate will be auto-detected from lite.json or source code metadata.

### Checking Size

```bash
lite size
```

## Configuration

### Using lite.json

Edit `lite.json` to configure your board, MCU, and other settings.

### Using Source Code Metadata

Add metadata comments to `src/main.cpp` to override lite.json settings:

```cpp
// LITE: port=COM6, baud=115200, mcu=atmega328p, programmer=arduino
#include "ArduLite.h"
```

Available metadata keys:
- `port` - Serial port (e.g., COM6, /dev/ttyUSB0)
- `baud` - Baud rate (e.g., 115200)
- `mcu` - Microcontroller (e.g., atmega328p)
- `programmer` - Programmer type (e.g., arduino)

## Project Structure

- `src/main.cpp` - Your main code (edit here!)
- `core/` - Full ArduLite library with all features:
  - ArduLiteDigital - Digital I/O
  - ArduLiteAnalog - Analog I/O
  - ArduLitePWM - PWM output
  - ArduLiteUART - Serial communication
  - ArduLiteLED - LED functions
  - ArduLiteServo - Servo control
  - ArduLiteI2C - I2C communication
  - ArduLiteSPI - SPI communication
  - ArduLiteKeypad - Keypad input
  - ArduLiteLCD - LCD display
  - And more!
- `lib/` - Add your custom libraries here
- `build/` - Output binaries (auto-generated)
