# 🛡️ MYM-PC | ADB, Fastboot & APK Toolkit v1.5 (Windows Portable)

**MYM-PC** ဖုန်းဆိုင်အတွက် **⚡ ADB & Fastboot သက်သက်** နှင့် **📦 APK Manager & Adware သက်သက်** ခွဲခြားတည်ဆောက်ထားသော Portable Windows Software ဖြစ်ပါသည်။

---

## 📥 Direct Download (Windows 64-bit — v1.5.0)

👉 **[MYM-PC-ADB-APK-Toolkit-v1.5-Windows.zip ကို တိုက်ရိုက် Download ဆွဲရန်](https://github.com/chit785786689-pixel/adb-adware-remover/raw/v1.5.0/releases/MYM-PC-ADB-APK-Toolkit-v1.5-Windows.zip)**

👉 **On-Phone Android Rescue APK (25 KB):** [MYM-PC-Rescue-v1.0.apk](https://github.com/chit785786689-pixel/adb-adware-remover/raw/rescue-apk-v1.0.0/releases/MYM-PC-Rescue-v1.0.apk)

---

## ✨ What's New in v1.5.0

- **🚀 Full Fastboot Toolkit (`fastboot.exe`):** Auto-downloaded alongside `adb.exe`; supports `fastboot devices`, `fastboot getvar all`, `reboot`, `reboot recovery`, `reboot bootloader`, `reboot fastboot` (FastbootD), `set_active a/b`, and a custom Fastboot command terminal.
- **📥 Samsung Download (Odin) Mode:**
  - Via ADB: `adb reboot download`
  - Via Samsung USB Modem COM Port (MTP/Modem mode): auto-detects `SAMSUNG Mobile USB Modem (COMx)` and sends `AT+FUS?` to enter Download Mode cleanly (helpful when volume keys are broken).
- **⚡ Expanded ADB Diagnostics & Authorized Shortcuts:** Storage (`df -h`), Battery Dump, Screen Resolution/DPI, Recent Logcat, plus authorized-ADB launchers for Settings, Developer Options, Wi-Fi, Chrome, and YouTube.
- **📦 Separate APK Manager & Adware Workspace:** Real APK Icons, Live Ad Detector, 1-Click Auto Clean Known Adware, PC-to-Phone Single/Split APK Installer, Hijacker Inspector, and APK / Root Account Data Backup & Restore.

---

## 🔧 Build from Source

```bash
./build.sh
```
