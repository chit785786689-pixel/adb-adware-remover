package main

import "strings"

// AdwareSignature represents a known adware, fake cleaner, or intrusive pop-up package pattern.
type AdwareSignature struct {
	Pattern  string // Exact package or prefix (when ends with '.')
	Category string // Burmese/English category label
}

// Curated database of known intrusive adware, fake cleaners/boosters, hidden overlay malware,
// and pop-up junk apps commonly seen in mobile repair shops.
var knownAdwareSignatures = []AdwareSignature{
	// Cheetah Mobile / Clean Master / Fake Cleaners & Boosters
	{Pattern: "com.cleanmaster.", Category: "Fake Cleaner / Adware (Clean Master)"},
	{Pattern: "com.cmcm.", Category: "Intrusive Adware (Cheetah Mobile)"},
	{Pattern: "com.ksmobile.", Category: "Fake Security / Adware"},
	{Pattern: "com.ijinshan.", Category: "Fake Cleaner / Adware"},
	{Pattern: "com.dianxinos.", Category: "Fake Battery Saver / Adware (DU)"},
	{Pattern: "com.duapps.", Category: "Intrusive Adware (DU Apps)"},
	{Pattern: "com.apusapps.", Category: "Adware Launcher / Booster (APUS)"},
	{Pattern: "com.qihoo.security", Category: "Fake Antivirus / Adware (360)"},
	{Pattern: "com.qihoo.cleandroid", Category: "Fake Cleaner / Adware (360)"},
	{Pattern: "com.360.mobilesafe", Category: "Intrusive Security / Adware"},
	{Pattern: "com.noxgroup.app.cleaner", Category: "Fake Cleaner / Adware (NoxCleaner)"},
	{Pattern: "com.noxgroup.app.security", Category: "Fake Antivirus / Adware (NoxSecurity)"},
	{Pattern: "com.one.security", Category: "Fake Antivirus / Pop-up Adware"},
	{Pattern: "com.keepclean.", Category: "Fake Cleaner / Pop-up Adware"},
	{Pattern: "com.fancyclean.", Category: "Fake Cleaner / Adware"},
	{Pattern: "com.fancybattery.", Category: "Fake Battery Saver / Adware"},
	{Pattern: "com.fancysecurity.", Category: "Fake Antivirus / Adware"},
	{Pattern: "com.fancylock.", Category: "Adware AppLock"},
	{Pattern: "com.lionmobi.", Category: "Fake Cleaner / Pop-up Adware"},
	{Pattern: "com.hawk.security", Category: "Fake Security / Adware"},
	{Pattern: "com.hi.security", Category: "Fake Security / Adware"},
	{Pattern: "com.ace.cleaner", Category: "Fake Cleaner / Adware"},
	{Pattern: "com.mobo.clean", Category: "Fake Cleaner / Adware"},
	{Pattern: "com.ludashi.", Category: "Adware Benchmark / Cleaner"},

	// Generic Fake Cleaners, Boosters, Coolers, Flashlights, Launchers
	{Pattern: "com.super.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.phone.booster", Category: "Fake RAM Booster Adware"},
	{Pattern: "com.fast.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.ultra.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.max.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.smart.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.junk.cleaner", Category: "Fake Junk Cleaner Adware"},
	{Pattern: "com.ram.booster", Category: "Fake RAM Booster Adware"},
	{Pattern: "com.speed.booster", Category: "Fake Speed Booster Adware"},
	{Pattern: "com.turbo.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.space.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.power.clean", Category: "Fake Cleaner Adware"},
	{Pattern: "com.rocket.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.tap.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.easy.cleaner", Category: "Fake Cleaner Adware"},
	{Pattern: "com.phone.master.clean", Category: "Fake Cleaner Adware"},
	{Pattern: "com.cooler.master", Category: "Fake CPU Cooler Adware"},
	{Pattern: "com.cpu.cooler", Category: "Fake CPU Cooler Adware"},
	{Pattern: "com.battery.doctor", Category: "Fake Battery Saver Adware"},
	{Pattern: "com.virus.cleaner", Category: "Fake Antivirus Adware"},
	{Pattern: "com.antivirus.clean", Category: "Fake Antivirus Adware"},
	{Pattern: "com.all.in.one.toolbox", Category: "Adware Toolbox"},

	// Adware Keyboards, Weather, Launchers, Caller Screens, Pop-up Apps
	{Pattern: "com.cootek.smartinputv5", Category: "Pop-up Ad Keyboard (TouchPal)"},
	{Pattern: "com.touchpal.", Category: "Pop-up Ad Keyboard (TouchPal)"},
	{Pattern: "com.jb.emoji", Category: "Adware Emoji Keyboard"},
	{Pattern: "com.ikeyboard.", Category: "Adware Keyboard"},
	{Pattern: "com.gomo.", Category: "Pop-up Adware Suite (GOMO)"},
	{Pattern: "com.jiubang.", Category: "Pop-up Adware (GO Launcher/Apps)"},
	{Pattern: "com.gau.go.launcherex", Category: "Adware Launcher (GO)"},
	{Pattern: "com.amber.weather", Category: "Adware Weather Popup"},
	{Pattern: "com.amberweather.", Category: "Adware Weather Popup"},
	{Pattern: "com.hi.app.launcher", Category: "Adware Launcher"},
	{Pattern: "com.cool.launcher", Category: "Adware Launcher"},
	{Pattern: "com.flashlight.bright", Category: "Adware Flashlight"},
	{Pattern: "com.super.flashlight", Category: "Adware Flashlight"},
	{Pattern: "com.caller.screen.color", Category: "Adware Caller Screen"},
	{Pattern: "com.hd.wallpaper.live", Category: "Adware Wallpaper"},
	{Pattern: "com.step.counter.pedometer", Category: "Adware Pedometer"},
	{Pattern: "com.wifi.master.free", Category: "Adware Wi-Fi Tool"},
	{Pattern: "com.ad.push", Category: "Push Adware"},
	{Pattern: "com.pop.ads", Category: "Popup Adware"},
	{Pattern: "com.fullscreen.ad", Category: "Fullscreen Adware"},
	{Pattern: "com.fotoable.", Category: "Intrusive Adware App"},
}

// matchKnownAdware checks whether a package matches the curated signature database.
func matchKnownAdware(pkg string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(pkg))
	for _, sig := range knownAdwareSignatures {
		if strings.HasSuffix(sig.Pattern, ".") {
			if strings.HasPrefix(lower, sig.Pattern) {
				return true, sig.Category
			}
		} else {
			if lower == sig.Pattern || strings.HasPrefix(lower, sig.Pattern+".") {
				return true, sig.Category
			}
		}
	}
	return false, ""
}
