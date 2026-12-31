# 🛡️ ADB Adware & Virus Remover (Windows Portable)

ဖုန်းတွင် ကြော်ငြာ (Ads / Virus) များ အဆက်မပြတ်တက်နေ၍ ဘာမှနှိပ်မရခြင်း၊ Settings ဝင်မရခြင်းများကို **USB ADB** ဖြင့် Windows PC မှ ချက်ချင်းရှာဖွေဖျက်ဆီးနိုင်သော Portable Software ဖြစ်ပါသည်။

A lightweight, single-executable Windows tool (Burmese + English UI) to detect, neutralize, and uninstall stubborn Android pop-up adware and viruses over USB ADB — even when ads block touch input or Settings.

---

## 📥 Direct Download (Windows 64-bit)

👉 **[ADB-Adware-Remover-Windows.zip ကို တိုက်ရိုက် Download ဆွဲရန် (2.9 MB)](https://github.com/chit785786689-pixel/adb-adware-remover/raw/main/releases/ADB-Adware-Remover-Windows.zip)**

1. `ADB-Adware-Remover-Windows.zip` ကို Download ဆွဲပြီး Zip ဖြည်ပါ။
2. `ADB-Adware-Remover.exe` ကို Double-Click နှိပ်၍ ဖွင့်ပါ။
3. PC တွင် `adb.exe` မရှိသေးပါက Software ထဲရှိ **Google ADB Auto-Download** ခလုတ်ကို နှိပ်၍ အလိုအလျောက် ဒေါင်းလုဒ်ဆွဲနိုင်ပါသည်။

---

## ✨ Features

- **🎯 Live Ad Detector (လက်ရှိ Screen ပေါ်တက်နေတဲ့ ကြော်ငြာ App ဖမ်းစက်):** Detects the active foreground & overlay (`TYPE_APPLICATION_OVERLAY`) package popping up on screen and removes it in 1 click.
- **⚡ Quick Remove:** Directly remove a known adware package by name without opening phone Settings.
- **💣 One-Click Nuke:** Automatically revokes Overlay permission → strips malicious Accessibility Services → removes Device Admin → Force Stops → Clears Data → Uninstalls (`pm uninstall`, fallback `pm uninstall --user 0`, fallback `pm disable-user --user 0`).
- **🔍 Smart Adware Scanner:** Flags apps with Overlay permissions, Hidden Launcher Icons, Accessibility hijacks, Active Device Admins, sideloaded non-Play-Store APKs, and suspicious adware keywords, while protecting critical Android OS core packages.
- **🚑 Rescue Shortcuts & ADB Terminal:** Open Settings / App Manager / Overlay / Accessibility settings directly, clear all Accessibility hijacks, send Home/Back keys, reboot to Safe Mode, or run custom ADB commands.
- **🌐 Bilingual UI:** Myanmar (မြန်မာ) & English toggle.

---

## 💡 ကြော်ငြာတက်လွန်းလို့ USB Debugging / Allow နှိပ်မရပါက

1. ဖုန်း Power ပိတ် → ပြန်ဖွင့်ပြီး Logo တက်ချိန် **Volume Down (အသံတိုးခလုတ်)** ကို Lock Screen ရောက်သည်အထိ ဖိထား၍ **Safe Mode** ဝင်ပါ။
2. Safe Mode ထဲရောက်လျှင် ကြော်ငြာ App အားလုံး ရပ်သွားမည်ဖြစ်၍ **Settings → Developer Options → USB Debugging** ဖွင့်ပြီး ဤ Software ဖြင့် ချိတ်ဆက်ဖျက်နိုင်ပါသည်။

---

## 🔧 Build from Source

Requires Go 1.24+ (zero external dependencies):

```bash
./build.sh
```
