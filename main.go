//go:build windows

package main

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassEx = user32.NewProc("RegisterClassExW")
	pCreateWindowEx  = user32.NewProc("CreateWindowExW")
	pDefWindowProc   = user32.NewProc("DefWindowProcW")
	pGetMessage      = user32.NewProc("GetMessageW")
	pTranslate       = user32.NewProc("TranslateMessage")
	pDispatch        = user32.NewProc("DispatchMessageW")
	pPostQuit        = user32.NewProc("PostQuitMessage")
	pShowWindow      = user32.NewProc("ShowWindow")
	pSendMessage     = user32.NewProc("SendMessageW")
	pSetWindowText   = user32.NewProc("SetWindowTextW")
	pEnableWindow    = user32.NewProc("EnableWindow")
	pLoadCursor      = user32.NewProc("LoadCursorW")
	pFillRect        = user32.NewProc("FillRect")
	pDrawText        = user32.NewProc("DrawTextW")
	pAdjustRect      = user32.NewProc("AdjustWindowRectEx")
	pGetMetrics      = user32.NewProc("GetSystemMetrics")
	pInvalidate      = user32.NewProc("InvalidateRect")
	pDestroy         = user32.NewProc("DestroyWindow")
	pGetDC           = user32.NewProc("GetDC")
	pReleaseDC       = user32.NewProc("ReleaseDC")
	pGetTextFace     = gdi32.NewProc("GetTextFaceW")
	pCreateFont      = gdi32.NewProc("CreateFontW")
	pCreateBrush     = gdi32.NewProc("CreateSolidBrush")
	pSetTextColor    = gdi32.NewProc("SetTextColor")
	pSetBkMode       = gdi32.NewProc("SetBkMode")
	pSelectObject    = gdi32.NewProc("SelectObject")
	pGetModule       = kernel32.NewProc("GetModuleHandleW")
	pGetOpen         = comdlg32.NewProc("GetOpenFileNameW")
	pDragAccept      = shell32.NewProc("DragAcceptFiles")
	pDragQuery       = shell32.NewProc("DragQueryFileW")
	pDragFinish      = shell32.NewProc("DragFinish")
)

const (
	idBrowse = 1
	idGo     = 2
	idCheck  = 3
	idFolder = 4
	idLang   = 5

	wmDestroy, wmCommand, wmSetFont, wmDrawItem     = 0x2, 0x111, 0x30, 0x2B
	wmCtlColorEdit, wmCtlColorBtn, wmCtlColorStatic = 0x133, 0x135, 0x138
	wmDropFiles                                     = 0x233
	bmGetCheck                                      = 0xF0

	wsChild, wsVisible, wsTab, wsBorder = 0x40000000, 0x10000000, 0x10000, 0x800000
	wsWindow                            = 0x00C00000 | 0x00080000 | 0x00020000 // caption|sysmenu|minimize
	exRtlLayout, exAcceptFiles          = 0x400000, 0x10
	cw, ch                              = 520, 545
	bsOwnerDraw, bsCheckbox             = 0xB, 0x3
	ssCenter, ssLeft                    = 0x1, 0x0
	esReadonly, esAutoHScroll           = 0x800, 0x80
)

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var (
	cBg     = rgb(246, 248, 252)
	cText   = rgb(30, 40, 60)
	cMuted  = rgb(100, 112, 135)
	cGreen  = rgb(46, 160, 110)
	cGreenD = rgb(40, 130, 92)
	cGray   = rgb(205, 210, 220)
	cOK     = rgb(30, 130, 80)
	cErr    = rgb(200, 50, 50)

	brBg                                               uintptr
	fTitle, fBody, fSmall, fBtn                        uintptr
	hMain, hPath, hCheck, hHint, hStatus, hGo, hFolder uintptr
	hBrowse                                            uintptr
	statusColor                                        = cMuted
	curFile, lastOut                                   string
	curFiles                                           []string
	multiMsg                                           string
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

var isAr = true

type strs struct {
	win, title, sub, browse, check, convert, start, ready, folder, ok, saved, errp, toggle, dlg, flt1, flt2 string
	hintNew, hintRepl                                                                                       string
	notes                                                                                                   map[string]string
	empty, binary                                                                                           string
	multiSel, multiDone, multiFail, hintNewM, hintReplM                                                     string
}

var strAr = strs{
	win: "مصلح الترجمة العربي", title: "مصلح الترجمة العربي",
	sub:    "اسحب ملف ترجمة أو أكتر هنا أو اختارهم بالزر. بيشتغل مع srt و ass و ssa و vtt و sub و smi و txt و lrc.",
	browse: "اختيار ملفات", check: "استبدال الملف الأصلي (نفس المكان)", convert: "تحويل إلى UTF-8",
	start: "ابدأ باختيار ملف ترجمة أو أكتر.", ready: "الملفات جاهزة. اضغط تحويل.", folder: "فتح الفولدر",
	ok: "تم بنجاح", saved: "اتحفظ: ", errp: "حصل خطأ: ", toggle: "English", dlg: "اختار ملفات الترجمة",
	flt1: "ملفات الترجمة", flt2: "كل الملفات",
	hintNew:  "هيتحفظ ملف جديد جنب الأصلي باسم %NEW% والأصلي مابيتغيرش",
	hintRepl: "الملف الأصلي هيتغير، ومعاه نسخة احتياطية باسم %BAK%",
	notes: map[string]string{"utf8bom": "كان UTF-8 أصلاً. اتحفظت نسخة نضيفة.", "utf16": "كان UTF-16. اتحول لـ UTF-8.",
		"utf8": "كان UTF-8 من غير BOM. ضفت BOM علشان المشغلات تتعرف عليه.", "cp1256": "كان عربي Windows-1256. اتحول لـ UTF-8."},
	multiSel: "اتختار %N% ملفات", multiDone: "اتحول %OK% من %N% ملفات", multiFail: "فشل: ",
	hintNewM:  "هيتحفظ لكل ملف نسخة جديدة جنبه باسم *.UTF8 والأصول مابتتغيرش",
	hintReplM: "الملفات الأصلية هتتغير، ومع كل واحد نسخة احتياطية .bak",
	empty:     "الملف فاضي",
	binary:    "الملف ده مش نصي (ممكن يكون VobSub صوري). الأداة بتشتغل مع ملفات الترجمة النصية بس",
}

var strEn = strs{
	win: "Arabic Subtitle Fixer", title: "Arabic Subtitle Fixer",
	sub:    "Drag one or more subtitle files here or pick them with the button. Works with srt, ass, ssa, vtt, sub, smi, txt, lrc.",
	browse: "Browse", check: "Replace original file (same location)", convert: "Convert to UTF-8",
	start: "Start by choosing one or more subtitle files.", ready: "Files ready. Press Convert.", folder: "Open folder",
	ok: "Done", saved: "Saved: ", errp: "Error: ", toggle: "عربي", dlg: "Choose subtitle files",
	flt1: "Subtitle files", flt2: "All files",
	hintNew:  "A new file %NEW% will be saved next to the original. The original is not changed.",
	hintRepl: "The original will be changed. A backup is kept as %BAK%",
	notes: map[string]string{"utf8bom": "Already UTF-8. Saved a clean copy.", "utf16": "Was UTF-16. Converted to UTF-8.",
		"utf8": "Was UTF-8 without BOM. Added a BOM so players detect it.", "cp1256": "Was Arabic Windows-1256. Converted to UTF-8."},
	multiSel: "%N% files selected", multiDone: "Converted %OK% of %N% files", multiFail: "Failed: ",
	hintNewM:  "Each file gets a new copy next to it, named *.UTF8. Originals are not changed.",
	hintReplM: "The originals will be changed. Each one keeps a .bak backup.",
	empty:     "The file is empty",
	binary:    "This is not a text file (maybe an image-based VobSub). Only text subtitles are supported.",
}

func L() *strs {
	if isAr {
		return &strAr
	}
	return &strEn
}

var (
	children                         []uintptr
	statusKind                       int // 0 start, 1 ready, 2 success, 3 error
	lastNote, lastBakName, lastError string
	multiFailed                      bool
)

func fontOK(face string) bool {
	hdc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, hdc)
	f, _, _ := pCreateFont.Call(uintptr(^uint32(19)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(face))))
	old, _, _ := pSelectObject.Call(hdc, f)
	buf := make([]uint16, 64)
	pGetTextFace.Call(hdc, 64, uintptr(unsafe.Pointer(&buf[0])))
	pSelectObject.Call(hdc, old)
	return strings.EqualFold(syscall.UTF16ToString(buf), face)
}

func mkFont(h int32, bold bool, face string) uintptr {
	w := uintptr(400)
	if bold {
		w = 700
	}
	f, _, _ := pCreateFont.Call(uintptr(h), 0, 0, 0, w, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(face))))
	return f
}

func setFonts() {
	if isAr {
		face := "Arabic Typesetting"
		if !fontOK(face) {
			face = "Segoe UI"
			fTitle, fBody, fSmall, fBtn = mkFont(-30, true, face), mkFont(-18, false, face), mkFont(-16, false, face), mkFont(-22, true, face)
			return
		}
		fTitle, fBody, fSmall, fBtn = mkFont(-46, true, face), mkFont(-28, false, face), mkFont(-24, false, face), mkFont(-34, true, face)
		return
	}
	face := "Aptos"
	if !fontOK(face) {
		face = "Segoe UI"
	}
	fTitle, fBody, fSmall, fBtn = mkFont(-30, true, face), mkFont(-18, true, face), mkFont(-16, true, face), mkFont(-22, true, face)
}

// place mirrors x for Arabic (RTL) layout.
func place(x, w int) int {
	if isAr {
		return cw - x - w
	}
	return x
}

func child(class, text string, style uintptr, x, y, w, h int, id int, font uintptr, rtlCtl bool) uintptr {
	var ex uintptr
	if isAr && rtlCtl {
		ex = exRtlLayout
	}
	hw, _, _ := pCreateWindowEx.Call(ex, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|style, uintptr(place(x, w)), uintptr(y), uintptr(w), uintptr(h), hMain, uintptr(id), 0, 0)
	pSendMessage.Call(hw, wmSetFont, font, 1)
	children = append(children, hw)
	return hw
}

func setText(h uintptr, s string) { pSetWindowText.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func renderStatus() {
	t := L()
	switch statusKind {
	case 0:
		statusColor = cMuted
		setText(hStatus, t.start)
	case 1:
		statusColor = cMuted
		setText(hStatus, t.ready)
	case 2:
		statusColor = cOK
		msg := t.ok + "\r\n" + t.notes[lastNote]
		if lastBakName != "" {
			if isAr {
				msg += "\r\nالأصلي اتحفظ منه نسخة: " + lastBakName
			} else {
				msg += "\r\nOriginal backed up as: " + lastBakName
			}
		}
		msg += "\r\n" + t.saved + filepath.Base(lastOut)
		setText(hStatus, msg)
	case 3:
		statusColor = cErr
		setText(hStatus, t.errp+lastError)
	case 4:
		statusColor = cOK
		if multiFailed {
			statusColor = cErr
		}
		setText(hStatus, multiMsg)
	}
	pInvalidate.Call(hStatus, 0, 1)
}

func updateHint() {
	t := L()
	if curFile == "" {
		setText(hHint, "")
		return
	}
	if len(curFiles) > 1 {
		if checked() {
			setText(hHint, t.hintReplM)
		} else {
			setText(hHint, t.hintNewM)
		}
		return
	}
	name := filepath.Base(curFile)
	ext := filepath.Ext(name)
	if checked() {
		setText(hHint, strings.Replace(t.hintRepl, "%BAK%", name+".bak", 1))
	} else {
		setText(hHint, strings.Replace(t.hintNew, "%NEW%", strings.TrimSuffix(name, ext)+".UTF8"+ext, 1))
	}
}

func checked() bool {
	if hCheck == 0 {
		return false
	}
	r, _, _ := pSendMessage.Call(hCheck, bmGetCheck, 0, 0)
	return r == 1
}

func build() {
	t := L()
	wasChecked := checked()
	for _, h := range children {
		pDestroy.Call(h)
	}
	children = nil
	setFonts()
	setText(hMain, t.win)
	child("STATIC", t.title, ssCenter, 20, 44, 480, 56, 0, fTitle, false)
	child("STATIC", t.sub, ssCenter, 30, 104, 460, 58, 0, fSmall, false)
	hPath = child("EDIT", pathText(), wsBorder|esReadonly|esAutoHScroll, 20, 165, 360, 34, 0, fSmall, false)
	hBrowse = child("BUTTON", "", bsOwnerDraw|wsTab, 392, 163, 108, 38, idBrowse, fBody, false)
	hCheck = child("BUTTON", t.check, bsCheckbox|wsTab, 24, 220, 470, 30, idCheck, fBody, true)
	if wasChecked {
		pSendMessage.Call(hCheck, 0xF1, 1, 0)
	}
	hHint = child("STATIC", "", ssLeft, 24, 254, 470, 58, 0, fSmall, true)
	hGo = child("BUTTON", "", bsOwnerDraw|wsTab, 20, 320, 480, 60, idGo, fBtn, false)
	if curFile == "" {
		pEnableWindow.Call(hGo, 0)
	}
	hStatus = child("STATIC", "", ssCenter, 20, 394, 480, 100, 0, fSmall, false)
	hFolder = child("BUTTON", "", bsOwnerDraw|wsTab, 170, 500, 180, 34, idFolder, fBody, false)
	if statusKind != 2 {
		pShowWindow.Call(hFolder, 0)
	}
	child("BUTTON", "", bsOwnerDraw|wsTab, 20, 8, 90, 30, idLang, fBody, false)
	updateHint()
	renderStatus()
}

func pathText() string {
	if len(curFiles) > 1 {
		return strings.Replace(L().multiSel, "%N%", strconv.Itoa(len(curFiles)), 1)
	}
	return curFile
}

func setFiles(ps []string) {
	if len(ps) == 0 {
		return
	}
	ps = dedupe(ps)
	curFiles = ps
	curFile = ps[0]
	setText(hPath, pathText())
	pEnableWindow.Call(hGo, 1)
	pInvalidate.Call(hGo, 0, 1)
	pShowWindow.Call(hFolder, 0)
	statusKind = 1
	renderStatus()
	updateHint()
}

type ofn struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

func pick() []string {
	filter := utf16s(L().flt1 + "\x00*.srt;*.ass;*.ssa;*.vtt;*.sub;*.smi;*.sami;*.txt;*.lrc\x00" + L().flt2 + "\x00*.*\x00\x00")
	buf := make([]uint16, 65536)
	o := ofn{hwndOwner: hMain, lpstrFilter: &filter[0], nFilterIndex: 1, lpstrFile: &buf[0], nMaxFile: 65536,
		lpstrTitle: u16(L().dlg), Flags: 0x1000 | 0x800 | 0x80000 | 0x200}
	o.lStructSize = uint32(unsafe.Sizeof(o))
	r, _, _ := pGetOpen.Call(uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		return nil
	}
	// Multi-select returns: dir NUL file1 NUL file2 NUL NUL. One file returns the full path.
	var parts []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, syscall.UTF16ToString(buf[start:i]))
			start = i + 1
		}
	}
	if len(parts) <= 1 {
		return parts
	}
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(parts[0], f))
	}
	return out
}

func utf16s(s string) []uint16 {
	u := []uint16{}
	for _, r := range s {
		if r < 0x10000 {
			u = append(u, uint16(r))
		} else {
			r -= 0x10000
			u = append(u, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		}
	}
	return u
}

type rect struct{ l, t, r, b int32 }
type drawItem struct {
	ctlType, ctlID, itemID, itemAction, itemState uint32
	hwndItem, hDC                                 uintptr
	rc                                            rect
	itemData                                      uintptr
}

func drawButton(d *drawItem) {
	t := L()
	var bg, fg uintptr = cGreen, rgb(255, 255, 255)
	label := t.convert
	switch d.ctlID {
	case idBrowse:
		bg, fg, label = cGray, cText, t.browse
	case idFolder:
		bg, fg, label = cGray, cText, t.folder
	case idLang:
		bg, fg, label = cGray, cText, t.toggle
	}
	if d.ctlID == idGo {
		if d.itemState&0x4 != 0 {
			bg, fg = cGray, cMuted
		} else if d.itemState&0x1 != 0 {
			bg = cGreenD
		}
	} else if d.itemState&0x1 != 0 {
		bg = rgb(185, 192, 206)
	}
	br, _, _ := pCreateBrush.Call(bg)
	pFillRect.Call(d.hDC, uintptr(unsafe.Pointer(&d.rc)), br)
	pSetBkMode.Call(d.hDC, 1)
	pSetTextColor.Call(d.hDC, fg)
	f := fBody
	if d.ctlID == idGo {
		f = fBtn
	}
	pSelectObject.Call(d.hDC, f)
	pDrawText.Call(d.hDC, uintptr(unsafe.Pointer(u16(label))), ^uintptr(0), uintptr(unsafe.Pointer(&d.rc)), 1|4|0x20)
}

func errText(err error) string {
	switch err {
	case errEmpty:
		return L().empty
	case errBinary:
		return L().binary
	}
	return err.Error()
}

func doConvertMulti() {
	files := dedupe(curFiles)
	outs, errs := convertBatch(files, checked())
	ok, failed := len(outs), len(errs)
	var fails []string
	for _, f := range files {
		if e, bad := errs[f]; bad && len(fails) < 2 {
			fails = append(fails, filepath.Base(f)+": "+errText(e))
		}
	}
	if ok > 0 {
		lastOut = outs[len(outs)-1]
	}
	t := L()
	msg := strings.Replace(strings.Replace(t.multiDone, "%OK%", strconv.Itoa(ok), 1), "%N%", strconv.Itoa(len(files)), 1)
	if failed > 0 {
		msg += "\r\n" + t.multiFail + strings.Join(fails, " | ")
		if failed > len(fails) {
			msg += " ..."
		}
	}
	multiMsg, multiFailed = msg, failed > 0
	statusKind = 4
	renderStatus()
	if ok > 0 {
		pShowWindow.Call(hFolder, 5)
	}
}

func doConvert() {
	if len(curFiles) > 1 {
		doConvertMulti()
		return
	}
	out, note, err := convert(curFile, checked())
	if err != nil {
		switch err {
		case errEmpty:
			lastError = L().empty
		case errBinary:
			lastError = L().binary
		default:
			lastError = err.Error()
		}
		statusKind = 3
		renderStatus()
		return
	}
	lastOut, lastNote, lastBakName = out, note, lastBak
	statusKind = 2
	renderStatus()
	pShowWindow.Call(hFolder, 5)
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch wp & 0xFFFF {
		case idBrowse:
			setFiles(pick())
		case idGo:
			if curFile != "" {
				doConvert()
			}
		case idCheck:
			updateHint()
		case idLang:
			isAr = !isAr
			build()
		case idFolder:
			if lastOut != "" {
				exec.Command("explorer.exe", "/select,"+lastOut).Start()
			}
		}
		return 0
	case wmDrawItem:
		drawButton((*drawItem)(unsafe.Pointer(lp)))
		return 1
	case wmDropFiles:
		n, _, _ := pDragQuery.Call(wp, 0xFFFFFFFF, 0, 0)
		var ps []string
		for i := uintptr(0); i < n; i++ {
			buf := make([]uint16, 1024)
			pDragQuery.Call(wp, i, uintptr(unsafe.Pointer(&buf[0])), 1024)
			ps = append(ps, syscall.UTF16ToString(buf))
		}
		pDragFinish.Call(wp)
		setFiles(ps)
		return 0
	case wmCtlColorStatic, wmCtlColorBtn, wmCtlColorEdit:
		c := cText
		if lp == hStatus {
			c = statusColor
		} else if lp == hHint {
			c = cMuted
		}
		pSetTextColor.Call(wp, c)
		pSetBkMode.Call(wp, 1)
		return brBg
	case wmDestroy:
		pPostQuit.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

type wndClass struct {
	cbSize        uint32
	style         uint32
	proc          uintptr
	clsExtra      int32
	wndExtra      int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	menu          *uint16
	class         *uint16
	hIconSm       uintptr
}
type point struct{ x, y int32 }
type msgT struct {
	hwnd    uintptr
	message uint32
	wp, lp  uintptr
	time    uint32
	pt      point
}

func main() {
	inst, _, _ := pGetModule.Call(0)
	brBg, _, _ = pCreateBrush.Call(cBg)
	cur, _, _ := pLoadCursor.Call(0, 32512)
	wc := wndClass{proc: syscall.NewCallback(wndProc), hInstance: inst, hCursor: cur, hbrBackground: brBg, class: u16("SubFixWnd")}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	rc := rect{0, 0, cw, ch}
	pAdjustRect.Call(uintptr(unsafe.Pointer(&rc)), wsWindow, 0, exAcceptFiles)
	ww, wh := int(rc.r-rc.l), int(rc.b-rc.t)
	sw, _, _ := pGetMetrics.Call(0)
	sh, _, _ := pGetMetrics.Call(1)
	hMain, _, _ = pCreateWindowEx.Call(exAcceptFiles, uintptr(unsafe.Pointer(u16("SubFixWnd"))),
		uintptr(unsafe.Pointer(u16(L().win))), wsWindow,
		(sw-uintptr(ww))/2, (sh-uintptr(wh))/2, uintptr(ww), uintptr(wh), 0, 0, inst, 0)
	pDragAccept.Call(hMain, 1)

	build()

	pShowWindow.Call(hMain, 5)
	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
