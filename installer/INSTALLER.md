# ArduLite Installer

Windows installer untuk ArduLite Command-Line Interface.

## Build Installer

Dari root directory, jalankan build script:

```powershell
.\build.ps1 -Target installer
```

Atau untuk build semua (CLI + Installer):

```powershell
.\build.ps1
```

### Requirements
- Go 1.20+
- PowerShell (untuk build script)

## What it installs

1. **ArduLite CLI Binary** (`lite.exe`)
   - Disimpan di: `C:\Program Files\ArduLite`
   - Ditambahkan ke PATH secara otomatis

2. **AVR Toolchain**
   - avr-gcc
   - avrdude
   - Diinstall via Scoop

## How to use installer

1. Jalankan `ArduLite-CLI-Installer.exe` sebagai Administrator
2. Installer akan:
   - Membuat folder `C:\Program Files\ArduLite`
   - Copy `lite.exe` ke sana
   - Install Scoop (jika belum ada)
   - Install avr-gcc dan avrdude via Scoop
   - Menambahkan ArduLite ke PATH
3. Restart terminal atau reload PATH
4. Gunakan command `lite` dari mana saja

## Uninstall

1. Delete folder: `C:\Program Files\ArduLite`
2. Hapus dari PATH jika diperlukan
3. Uninstall Scoop packages: `scoop uninstall avr-gcc avrdude` (optional)
