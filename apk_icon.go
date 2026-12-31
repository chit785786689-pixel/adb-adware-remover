package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	maxIconAPKBytes = 64 * 1024 * 1024 // Skip pulling giant >64MB game APKs for live icons
	maxIconImgBytes = 2 * 1024 * 1024  // Max 2MB extracted icon image
)

type APKMeta struct {
	Label       string
	IconData    []byte
	ContentType string // image/png, image/webp, image/jpeg
}

type IconCache struct {
	mu      sync.RWMutex
	mem     map[string]*APKMeta
	sem     chan struct{}
	diskDir string
}

func NewIconCache() *IconCache {
	dir := filepath.Join(exeDir(), "MYM-PC-Cache", "icons")
	_ = os.MkdirAll(dir, 0o755)
	return &IconCache{
		mem:     make(map[string]*APKMeta),
		sem:     make(chan struct{}, 3), // At most 3 concurrent ADB APK pulls
		diskDir: dir,
	}
}

func (c *IconCache) key(serial, pkg string) string {
	return serial + "|" + pkg
}

func (c *IconCache) Get(serial, pkg string) (*APKMeta, bool) {
	k := c.key(serial, pkg)
	c.mu.RLock()
	m, ok := c.mem[k]
	c.mu.RUnlock()
	if ok {
		return m, true
	}

	// Check local disk cache
	safe := sanitizeDirPart(pkg)
	for _, pair := range []struct {
		ext string
		ct  string
	}{
		{".png", "image/png"},
		{".webp", "image/webp"},
		{".jpg", "image/jpeg"},
	} {
		p := filepath.Join(c.diskDir, safe+pair.ext)
		if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
			labelBytes, _ := os.ReadFile(filepath.Join(c.diskDir, safe+".label"))
			meta := &APKMeta{
				Label:       strings.TrimSpace(string(labelBytes)),
				IconData:    data,
				ContentType: pair.ct,
			}
			c.mu.Lock()
			c.mem[k] = meta
			c.mu.Unlock()
			return meta, true
		}
	}
	return nil, false
}

func (c *IconCache) Put(serial, pkg string, meta *APKMeta) {
	if meta == nil {
		return
	}
	k := c.key(serial, pkg)
	c.mu.Lock()
	c.mem[k] = meta
	c.mu.Unlock()

	if len(meta.IconData) > 0 {
		safe := sanitizeDirPart(pkg)
		ext := ".png"
		switch meta.ContentType {
		case "image/webp":
			ext = ".webp"
		case "image/jpeg":
			ext = ".jpg"
		}
		_ = os.MkdirAll(c.diskDir, 0o755)
		_ = os.WriteFile(filepath.Join(c.diskDir, safe+ext), meta.IconData, 0o644)
		if meta.Label != "" {
			_ = os.WriteFile(filepath.Join(c.diskDir, safe+".label"), []byte(meta.Label), 0o644)
		}
	}
}

// FetchPackageIcon retrieves the real app icon & label for a package via local backup or ADB pull.
func (m *ADBManager) FetchPackageIcon(cache *IconCache, serial, pkg string) (*APKMeta, error) {
	if err := validatePackageName(pkg); err != nil {
		return nil, err
	}
	if cached, ok := cache.Get(serial, pkg); ok {
		return cached, nil
	}

	// Fast path: check if we already have a local backup APK for this package
	if backups, err := ListBackups(); err == nil {
		for _, b := range backups {
			if b.PackageName == pkg && len(b.APKFiles) > 0 {
				for _, f := range b.APKFiles {
					if meta, err := ExtractAPKMetaFromFile(filepath.Join(b.DirPath, f)); err == nil && len(meta.IconData) > 0 {
						cache.Put(serial, pkg, meta)
						return meta, nil
					}
				}
			}
		}
	}

	// Limit concurrent ADB pulls so USB connection stays responsive
	cache.sem <- struct{}{}
	defer func() { <-cache.sem }()

	// Double-check cache after acquiring semaphore
	if cached, ok := cache.Get(serial, pkg); ok {
		return cached, nil
	}

	pathOut, err := m.Shell(serial, 8*time.Second, "pm", "path", pkg)
	if err != nil {
		return nil, err
	}
	apkPaths := parsePMPaths(pathOut)
	if len(apkPaths) == 0 {
		return nil, errors.New("no apk path")
	}

	// Prefer base.apk
	targetPath := apkPaths[0]
	for _, p := range apkPaths {
		if strings.HasSuffix(strings.ToLower(p), "/base.apk") {
			targetPath = p
			break
		}
	}

	// Check file size on device before pulling so giant games don't stall USB
	if szOut, err := m.Shell(serial, 5*time.Second, "stat", "-c", "%s", targetPath); err == nil {
		var sz int64
		if _, scanErr := fmt.Sscanf(strings.TrimSpace(szOut), "%d", &sz); scanErr == nil && sz > maxIconAPKBytes {
			empty := &APKMeta{}
			cache.Put(serial, pkg, empty)
			return empty, errors.New("apk too large for live icon pull")
		}
	}

	tmpF, err := os.CreateTemp("", "mympc-icon-*.apk")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpF.Name()
	tmpF.Close()
	defer os.Remove(tmpPath)

	if _, err := m.RunDevice(serial, 25*time.Second, "pull", targetPath, tmpPath); err != nil {
		return nil, err
	}

	meta, err := ExtractAPKMetaFromFile(tmpPath)
	if err != nil {
		empty := &APKMeta{}
		cache.Put(serial, pkg, empty)
		return empty, err
	}
	cache.Put(serial, pkg, meta)
	return meta, nil
}

// ExtractAPKMetaFromFile extracts the launcher icon (PNG/WebP/JPG) and app label from an APK file in pure Go.
func ExtractAPKMetaFromFile(apkPath string) (*APKMeta, error) {
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return extractAPKMetaFromZip(&zr.Reader)
}

func extractAPKMetaFromZip(zr *zip.Reader) (*APKMeta, error) {
	fileMap := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		fileMap[f.Name] = f
	}

	meta := &APKMeta{}

	// Stage 1: Parse AndroidManifest.xml + resources.arsc for exact icon & label
	var iconResID, roundIconResID, labelResID uint32
	if mf, ok := fileMap["AndroidManifest.xml"]; ok {
		if raw, err := readZipEntry(mf, 8*1024*1024); err == nil {
			var directLabel string
			iconResID, roundIconResID, labelResID, directLabel = parseManifestAppAttrs(raw)
			if directLabel != "" {
				meta.Label = directLabel
			}
		}
	}

	var candidatePaths []string
	if arscFile, ok := fileMap["resources.arsc"]; ok && (iconResID != 0 || roundIconResID != 0 || labelResID != 0) {
		if raw, err := readZipEntry(arscFile, 32*1024*1024); err == nil {
			resolved := parseARSCResources(raw, []uint32{iconResID, roundIconResID, labelResID})
			if meta.Label == "" && labelResID != 0 {
				for _, s := range resolved[labelResID] {
					if s != "" && !strings.HasPrefix(s, "res/") {
						meta.Label = s
						break
					}
				}
			}
			for _, id := range []uint32{iconResID, roundIconResID} {
				if id != 0 {
					candidatePaths = append(candidatePaths, resolved[id]...)
				}
			}
		}
	}

	// Pick best raster image from ARSC-resolved icon paths
	if best := pickBestRasterFromPaths(fileMap, candidatePaths); best != nil {
		if data, ct, err := readIconZipEntry(best); err == nil {
			meta.IconData = data
			meta.ContentType = ct
			return meta, nil
		}
	}

	// Stage 2: Smart heuristic scan of ZIP entries (handles adaptive-only XML icons & obfuscated manifests)
	if best := pickBestHeuristicIcon(zr.File); best != nil {
		if data, ct, err := readIconZipEntry(best); err == nil {
			meta.IconData = data
			meta.ContentType = ct
			return meta, nil
		}
	}

	return meta, nil
}

func readZipEntry(f *zip.File, limit int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(limit) {
		return nil, errors.New("zip entry exceeds size limit")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, limit))
}

func detectImageContentType(name string, data []byte) string {
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return "image/png"
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp"
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	default:
		return "image/png"
	}
}

func isRasterIconPath(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".9.png") {
		return false
	}
	return strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg")
}

func densityScore(path string) int {
	lower := strings.ToLower(path)
	switch {
	case strings.Contains(lower, "xxhdpi"):
		return 50
	case strings.Contains(lower, "xxxhdpi"):
		return 48
	case strings.Contains(lower, "xhdpi"):
		return 40
	case strings.Contains(lower, "hdpi"):
		return 30
	case strings.Contains(lower, "mdpi"):
		return 20
	case strings.Contains(lower, "ldpi"):
		return 10
	default:
		return 25
	}
}

func readIconZipEntry(f *zip.File) ([]byte, string, error) {
	data, err := readZipEntry(f, maxIconImgBytes)
	if err != nil || len(data) < 32 {
		return nil, "", errors.New("invalid icon data")
	}
	// Verify valid raster magic bytes (skip binary XML disguised with odd names)
	ct := detectImageContentType(f.Name, data)
	if ct == "image/png" && !(len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})) {
		return nil, "", errors.New("not a valid png")
	}
	return data, ct, nil
}

func pickBestRasterFromPaths(fileMap map[string]*zip.File, paths []string) *zip.File {
	var best *zip.File
	bestScore := -1
	for _, p := range paths {
		if !isRasterIconPath(p) {
			continue
		}
		zf, ok := fileMap[p]
		if !ok {
			continue
		}
		sc := densityScore(p)
		if strings.Contains(strings.ToLower(p), "mipmap") {
			sc += 10
		}
		if zf.UncompressedSize64 >= 1024 && zf.UncompressedSize64 <= 256*1024 {
			sc += 5
		}
		if sc > bestScore {
			bestScore = sc
			best = zf
		}
	}
	return best
}

func pickBestHeuristicIcon(files []*zip.File) *zip.File {
	type scored struct {
		f     *zip.File
		score int
	}
	var cands []scored

	for _, f := range files {
		if !isRasterIconPath(f.Name) {
			continue
		}
		if f.UncompressedSize64 < 40 || f.UncompressedSize64 > maxIconImgBytes {
			continue
		}
		lower := strings.ToLower(f.Name)
		base := strings.ToLower(filepath.Base(f.Name))
		if !strings.HasPrefix(lower, "res/") {
			continue
		}

		score := 0
		switch {
		case strings.HasPrefix(base, "ic_launcher.") || strings.HasPrefix(base, "ic_launcher_round."):
			score += 130
		case strings.Contains(base, "ic_launcher"):
			score += 100
		case strings.Contains(base, "app_icon") || strings.Contains(base, "icon_app") || base == "icon.png" || base == "icon.webp" || base == "logo.png":
			score += 90
		case strings.Contains(base, "launcher"):
			score += 75
		case strings.Contains(lower, "mipmap"):
			score += 45
		default:
			continue
		}

		if strings.Contains(lower, "mipmap") {
			score += 20
		}
		score += densityScore(lower)

		if strings.Contains(base, "foreground") {
			score -= 15
		}
		if strings.Contains(base, "background") || strings.Contains(base, "monochrome") || strings.Contains(base, "notif") || strings.Contains(base, "stat_") {
			score -= 50
		}
		if score > 20 {
			cands = append(cands, scored{f: f, score: score})
		}
	}

	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].f.UncompressedSize64 > cands[j].f.UncompressedSize64
	})
	return cands[0].f
}

// --- Minimal Pure-Go Android Binary AXML & ARSC Parser ---

const (
	resStringPoolType       = 0x0001
	resTableType            = 0x0002
	resXMLType              = 0x0003
	resXMLResourceMapType   = 0x0180
	resXMLStartElementType  = 0x0102
	resTablePackageType     = 0x0200
	resTableTypeType        = 0x0201
	attrAndroidLabel        = 0x01010001
	attrAndroidIcon         = 0x01010002
	attrAndroidRoundIcon    = 0x0101052c
	typeReference           = 0x01
	typeString              = 0x03
)

func parseStringPool(chunk []byte) []string {
	if len(chunk) < 28 {
		return nil
	}
	headerSize := int(binary.LittleEndian.Uint16(chunk[2:4]))
	stringCount := int(binary.LittleEndian.Uint32(chunk[8:12]))
	flags := binary.LittleEndian.Uint32(chunk[16:20])
	stringsStart := int(binary.LittleEndian.Uint32(chunk[20:24]))
	isUTF8 := (flags & 0x00000100) != 0

	if stringCount <= 0 || stringCount > 200000 || headerSize+stringCount*4 > len(chunk) || stringsStart >= len(chunk) {
		return nil
	}

	out := make([]string, stringCount)
	for i := 0; i < stringCount; i++ {
		off := int(binary.LittleEndian.Uint32(chunk[headerSize+i*4 : headerSize+i*4+4]))
		pos := stringsStart + off
		if pos < 0 || pos >= len(chunk) {
			continue
		}
		if isUTF8 {
			// Skip char length (1 or 2 bytes)
			if pos >= len(chunk) {
				continue
			}
			if chunk[pos]&0x80 != 0 {
				pos += 2
			} else {
				pos++
			}
			if pos >= len(chunk) {
				continue
			}
			// Read byte length (1 or 2 bytes)
			byteLen := int(chunk[pos])
			if byteLen&0x80 != 0 && pos+1 < len(chunk) {
				byteLen = ((byteLen & 0x7F) << 8) | int(chunk[pos+1])
				pos += 2
			} else {
				pos++
			}
			if pos+byteLen <= len(chunk) {
				out[i] = string(chunk[pos : pos+byteLen])
			}
		} else {
			if pos+2 > len(chunk) {
				continue
			}
			charLen := int(binary.LittleEndian.Uint16(chunk[pos : pos+2]))
			pos += 2
			if charLen&0x8000 != 0 && pos+2 <= len(chunk) {
				charLen = ((charLen & 0x7FFF) << 16) | int(binary.LittleEndian.Uint16(chunk[pos:pos+2]))
				pos += 2
			}
			if pos+charLen*2 <= len(chunk) {
				u16 := make([]uint16, charLen)
				for j := 0; j < charLen; j++ {
					u16[j] = binary.LittleEndian.Uint16(chunk[pos+j*2 : pos+j*2+2])
				}
				out[i] = string(utf16.Decode(u16))
			}
		}
	}
	return out
}

func parseManifestAppAttrs(data []byte) (iconID, roundIconID, labelID uint32, directLabel string) {
	if len(data) < 8 || binary.LittleEndian.Uint16(data[0:2]) != resXMLType {
		return
	}
	headerSize := int(binary.LittleEndian.Uint16(data[2:4]))
	var stringsPool []string
	var resIDs []uint32

	pos := headerSize
	for pos+8 <= len(data) {
		cType := binary.LittleEndian.Uint16(data[pos : pos+2])
		cHdr := int(binary.LittleEndian.Uint16(data[pos+2 : pos+4]))
		cSize := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		if cSize < 8 || pos+cSize > len(data) {
			break
		}
		chunk := data[pos : pos+cSize]

		switch cType {
		case resStringPoolType:
			stringsPool = parseStringPool(chunk)
		case resXMLResourceMapType:
			cnt := (cSize - cHdr) / 4
			resIDs = make([]uint32, cnt)
			for i := 0; i < cnt; i++ {
				resIDs[i] = binary.LittleEndian.Uint32(chunk[cHdr+i*4 : cHdr+i*4+4])
			}
		case resXMLStartElementType:
			if cHdr+20 <= cSize {
				nameIdx := int(binary.LittleEndian.Uint32(chunk[cHdr+4 : cHdr+8]))
				tagName := ""
				if nameIdx >= 0 && nameIdx < len(stringsPool) {
					tagName = stringsPool[nameIdx]
				}
				if tagName == "application" {
					attrStart := int(binary.LittleEndian.Uint16(chunk[cHdr+8 : cHdr+10]))
					attrSize := int(binary.LittleEndian.Uint16(chunk[cHdr+10 : cHdr+12]))
					attrCount := int(binary.LittleEndian.Uint16(chunk[cHdr+12 : cHdr+14]))
					if attrSize >= 20 {
						base := cHdr + attrStart
						for i := 0; i < attrCount; i++ {
							aPos := base + i*attrSize
							if aPos+20 > cSize {
								break
							}
							aNameIdx := int(binary.LittleEndian.Uint32(chunk[aPos+4 : aPos+8]))
							valType := chunk[aPos+15]
							valData := binary.LittleEndian.Uint32(chunk[aPos+16 : aPos+20])

							var attrRes uint32
							if aNameIdx >= 0 && aNameIdx < len(resIDs) {
								attrRes = resIDs[aNameIdx]
							}
							attrName := ""
							if aNameIdx >= 0 && aNameIdx < len(stringsPool) {
								attrName = stringsPool[aNameIdx]
							}

							switch {
							case attrRes == attrAndroidIcon || attrName == "icon":
								if valType == typeReference {
									iconID = valData
								}
							case attrRes == attrAndroidRoundIcon || attrName == "roundIcon":
								if valType == typeReference {
									roundIconID = valData
								}
							case attrRes == attrAndroidLabel || attrName == "label":
								if valType == typeReference {
									labelID = valData
								} else if valType == typeString && int(valData) < len(stringsPool) {
									directLabel = stringsPool[valData]
								}
							}
						}
					}
					return
				}
			}
		}
		pos += cSize
	}
	return
}

func parseARSCResources(data []byte, targetIDs []uint32) map[uint32][]string {
	want := make(map[uint32]bool)
	for _, id := range targetIDs {
		if id != 0 {
			want[id] = true
		}
	}
	results := make(map[uint32][]string)
	if len(want) == 0 || len(data) < 12 || binary.LittleEndian.Uint16(data[0:2]) != resTableType {
		return results
	}

	hdrSize := int(binary.LittleEndian.Uint16(data[2:4]))
	var globalStrings []string

	pos := hdrSize
	for pos+8 <= len(data) {
		cType := binary.LittleEndian.Uint16(data[pos : pos+2])
		cHdr := int(binary.LittleEndian.Uint16(data[pos+2 : pos+4]))
		cSize := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		if cSize < 8 || pos+cSize > len(data) {
			break
		}
		chunk := data[pos : pos+cSize]

		switch cType {
		case resStringPoolType:
			if globalStrings == nil {
				globalStrings = parseStringPool(chunk)
			}
		case resTablePackageType:
			if len(chunk) >= 12 && globalStrings != nil {
				pkgID := binary.LittleEndian.Uint32(chunk[8:12])
				parseARSCPackage(chunk[cHdr:], pkgID, globalStrings, want, results)
			}
		}
		pos += cSize
	}
	return results
}

func parseARSCPackage(pkgBody []byte, pkgID uint32, globalStrings []string, want map[uint32]bool, results map[uint32][]string) {
	pos := 0
	for pos+8 <= len(pkgBody) {
		cType := binary.LittleEndian.Uint16(pkgBody[pos : pos+2])
		cHdr := int(binary.LittleEndian.Uint16(pkgBody[pos+2 : pos+4]))
		cSize := int(binary.LittleEndian.Uint32(pkgBody[pos+4 : pos+8]))
		if cSize < 8 || pos+cSize > len(pkgBody) {
			break
		}
		if cType == resTableTypeType && cSize >= 20 {
			chunk := pkgBody[pos : pos+cSize]
			typeID := uint32(chunk[8])
			flags := chunk[9]
			entryCount := int(binary.LittleEndian.Uint32(chunk[12:16]))
			entriesStart := int(binary.LittleEndian.Uint32(chunk[16:20]))
			isSparse := (flags & 0x01) != 0
			isOffset16 := (flags & 0x02) != 0

			for id := range want {
				if ((id >> 24) & 0xFF) != pkgID || ((id >> 16) & 0xFF) != typeID {
					continue
				}
				entryIdx := int(id & 0xFFFF)
				if entryIdx >= entryCount {
					continue
				}

				entryOff := -1
				if isSparse {
					// Sparse entries: uint16 idx, uint16 offset/4
					for i := 0; i < entryCount && cHdr+i*4+4 <= cSize; i++ {
						sIdx := int(binary.LittleEndian.Uint16(chunk[cHdr+i*4 : cHdr+i*4+2]))
						if sIdx == entryIdx {
							entryOff = int(binary.LittleEndian.Uint16(chunk[cHdr+i*4+2:cHdr+i*4+4])) * 4
							break
						}
					}
				} else if isOffset16 {
					offPos := cHdr + entryIdx*2
					if offPos+2 <= cSize {
						v := binary.LittleEndian.Uint16(chunk[offPos : offPos+2])
						if v != 0xFFFF {
							entryOff = int(v) * 4
						}
					}
				} else {
					offPos := cHdr + entryIdx*4
					if offPos+4 <= cSize {
						v := binary.LittleEndian.Uint32(chunk[offPos : offPos+4])
						if v != 0xFFFFFFFF {
							entryOff = int(v)
						}
					}
				}

				if entryOff < 0 {
					continue
				}
				ePos := entriesStart + entryOff
				if ePos+8 > cSize {
					continue
				}
				eSize := int(binary.LittleEndian.Uint16(chunk[ePos : ePos+2]))
				eFlags := binary.LittleEndian.Uint16(chunk[ePos+2 : ePos+4])
				isComplex := (eFlags & 0x0001) != 0
				if isComplex {
					continue
				}
				valPos := ePos + eSize
				if valPos+8 > cSize {
					continue
				}
				valType := chunk[valPos+3]
				valData := binary.LittleEndian.Uint32(chunk[valPos+4 : valPos+8])
				if valType == typeString && int(valData) < len(globalStrings) {
					s := globalStrings[valData]
					if s != "" {
						results[id] = append(results[id], s)
					}
				}
			}
		}
		pos += cSize
	}
}
