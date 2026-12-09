package ui

import (
	"image"
	"image/png"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/rurewa/codepic-app/internal/app"
	"github.com/rurewa/codepic-app/internal/config"
	"github.com/rurewa/codepic-app/internal/i18n"
	"github.com/rurewa/codepic-app/internal/render"
)

const debounceDelay = 400 * time.Millisecond

// Разумные границы для размера окна — защита от порчи конфига
// и невалидных значений.
const (
	minWindowW     = 400
	minWindowH     = 300
	defaultWindowW = 1400
	defaultWindowH = 900
)

type View struct {
	svc    *app.Service
	window fyne.Window

	editor  *widget.Entry
	preview *canvas.Image
	status  *widget.Label

	style       render.Style
	currentLang string
	lastPreset  string
	debounce    *time.Timer

	// Toolbar
	codeLangLabel *widget.Label
	themeLabel    *widget.Label
	langSelect    *widget.Select
	themeSelect   *widget.Select
	copyBtn       *widget.Button
	saveBtn       *widget.Button

	// Sidebar — Presets
	presetsHeader   *widget.Label
	presetSelect    *widget.Select
	loadPresetBtn   *widget.Button
	saveAsPresetBtn *widget.Button
	deletePresetBtn *widget.Button

	// Sidebar — Appearance
	appearanceHeader *widget.Label
	paddingLabel     *widget.Label
	fontLabel        *widget.Label
	radiusLabel      *widget.Label
	paddingSlider    *widget.Slider
	fontSlider       *widget.Slider
	radiusSlider     *widget.Slider
	lineNumsCheck    *widget.Check
	windowDotsCheck  *widget.Check
	shadowCheck      *widget.Check
	gradientCheck    *widget.Check
	transparentCheck *widget.Check

	// Sidebar — Settings
	settingsHeader *widget.Label
	uiLangLabel    *widget.Label
	uiLangSelect   *widget.Select

	// Tabs
	tabs           *container.AppTabs
	tabEditorItem  *container.TabItem
	tabPreviewItem *container.TabItem

	themeIDByName map[string]string
	langIDByName  map[string]string
	presetNames   []string
}

func NewView(svc *app.Service, w fyne.Window, resetWindow bool) *View {
	v := &View{
		svc:           svc,
		window:        w,
		currentLang:   "auto",
		themeIDByName: make(map[string]string),
		langIDByName:  make(map[string]string),
	}

	// Загружаем конфиг. Load() возвращает DefaultConfig() на ошибке,
	// поэтому cfg всегда валиден — просто может быть дефолтным.
	cfg, cfgErr := svc.Config()
	if cfgErr != nil {
		fyne.LogError("config load", cfgErr)
	}

	v.style = cfg.LastStyle
	if v.style == (render.Style{}) {
		v.style = render.DefaultStyle()
	}
	if cfg.LastLanguage != "" {
		v.currentLang = cfg.LastLanguage
	}
	if cfg.LastPreset != "" {
		v.lastPreset = cfg.LastPreset
	}
	if cfg.Language != "" {
		i18n.SetLanguage(i18n.Lang(cfg.Language))
	} else {
		i18n.SetLanguage(i18n.DetectSystem())
	}

	v.editor = v.buildEditor()
	v.preview = v.buildPreview()
	v.status = widget.NewLabel(i18n.T(i18n.Ready))

	sidebar := v.buildSidebar()
	toolbar := v.buildToolbar()

	if v.lastPreset != "" {
		for _, name := range v.presetNames {
			if name == v.lastPreset {
				v.presetSelect.SetSelected(name)
				break
			}
		}
	}

	v.tabEditorItem = container.NewTabItemWithIcon(i18n.T(i18n.TabEditor), theme.DocumentIcon(), v.editor)
	v.tabPreviewItem = container.NewTabItemWithIcon(i18n.T(i18n.TabPreview), theme.MediaPhotoIcon(), v.preview)
	v.tabs = container.NewAppTabs(v.tabEditorItem, v.tabPreviewItem)
	v.tabs.SetTabLocation(container.TabLocationTop)

	body := container.NewBorder(toolbar, v.status, nil, sidebar, v.tabs)
	w.SetContent(body)

	// Восстанавливаем размер окна (или сбрасываем, если --reset-window).
	v.restoreWindowState(cfg, resetWindow)

	// Ctrl+Tab — переключение между вкладками.
	w.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyTab, Modifier: fyne.KeyModifierControl},
		func(_ fyne.Shortcut) {
			if v.tabs.SelectedIndex() == 0 {
				v.tabs.SelectIndex(1)
			} else {
				v.tabs.SelectIndex(0)
			}
		},
	)

	w.SetCloseIntercept(func() {
		v.saveState()
		w.Close()
	})

	v.refreshPreview()
	return v
}

// restoreWindowState применяет сохранённый размер окна.
// Позиция не восстанавливается — публичный API Fyne её не предоставляет
// (desktop.Window не имеет методов Position/Move), а на Wayland
// позицией управляет композитор.
func (v *View) restoreWindowState(cfg config.Config, reset bool) {
	width, height := cfg.WindowWidth, cfg.WindowHeight
	if reset || width < minWindowW || height < minWindowH {
		width, height = defaultWindowW, defaultWindowH
	}
	v.window.Resize(fyne.NewSize(float32(width), float32(height)))
	v.window.CenterOnScreen()
}

// saveState сохраняет текущий стиль, язык, пресет и размер окна.
func (v *View) saveState() {
	if v.debounce != nil {
		v.debounce.Stop()
	}
	cfg, err := v.svc.Config()
	if err != nil {
		return
	}
	cfg.LastStyle = v.style
	cfg.LastLanguage = v.currentLang
	cfg.LastPreset = v.lastPreset
	cfg.Language = string(i18n.Current())

	// Сохраняем только размер окна. Позиция через публичный API
	// Fyne недоступна (desktop.Window не имеет Position()).
	if c := v.window.Canvas(); c != nil {
		size := c.Size()
		cfg.WindowWidth = int(size.Width)
		cfg.WindowHeight = int(size.Height)
	}

	_ = v.svc.SaveConfig(cfg)
}

// --- Виджеты ---

func (v *View) buildEditor() *widget.Entry {
	e := widget.NewMultiLineEntry()
	e.SetPlaceHolder("…")
	e.Wrapping = fyne.TextWrapOff
	e.SetMinRowsVisible(20)
	e.OnChanged = func(string) { v.scheduleRender() }
	return e
}

func (v *View) buildPreview() *canvas.Image {
	img := canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(600, 400))
	return img
}

func (v *View) buildToolbar() fyne.CanvasObject {
	langNames := []string{"Auto"}
	v.langIDByName["Auto"] = "auto"
	for _, l := range v.svc.ListLanguages() {
		if l.ID == "plaintext" {
			continue
		}
		langNames = append(langNames, l.Name)
		v.langIDByName[l.Name] = l.ID
	}
	v.langSelect = widget.NewSelect(langNames, func(name string) {
		v.currentLang = v.langIDByName[name]
		v.scheduleRender()
	})

	var selectedLangName string
	for name, id := range v.langIDByName {
		if id == v.currentLang {
			selectedLangName = name
			break
		}
	}
	if selectedLangName != "" {
		v.langSelect.SetSelected(selectedLangName)
	} else {
		v.langSelect.SetSelected("Auto")
		v.currentLang = "auto"
	}

	var themeNames []string
	var selectedThemeName string
	for _, th := range v.svc.ListThemes() {
		themeNames = append(themeNames, th.Name)
		v.themeIDByName[th.Name] = th.ID
		if th.ID == v.style.ThemeID {
			selectedThemeName = th.Name
		}
	}
	v.themeSelect = widget.NewSelect(themeNames, func(name string) {
		v.style.ThemeID = v.themeIDByName[name]
		v.scheduleRender()
	})
	if selectedThemeName != "" {
		v.themeSelect.SetSelected(selectedThemeName)
	}

	v.codeLangLabel = widget.NewLabel(i18n.T(i18n.CodeLanguageLabel))
	v.themeLabel = widget.NewLabel(i18n.T(i18n.ThemeLabel))

	v.copyBtn = widget.NewButton(i18n.T(i18n.CopyButton), v.onCopy)
	v.copyBtn.Importance = widget.HighImportance
	if !v.svc.HasClipboard() {
		v.copyBtn.Disable()
		v.copyBtn.SetText(i18n.T(i18n.CopyNoClipboardButton))
	}
	v.saveBtn = widget.NewButton(i18n.T(i18n.SaveButton), v.onSave)

	return container.NewHBox(
		v.codeLangLabel, v.langSelect,
		v.themeLabel, v.themeSelect,
		widget.NewSeparator(),
		v.copyBtn, v.saveBtn,
	)
}

func (v *View) buildSidebar() fyne.CanvasObject {
	// --- Пресеты ---
	v.presetsHeader = widget.NewLabelWithStyle(i18n.T(i18n.PresetsHeader), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v.presetSelect = widget.NewSelect([]string{}, func(string) {})
	v.reloadPresets()

	v.loadPresetBtn = widget.NewButton(i18n.T(i18n.LoadPresetButton), v.onLoadPreset)
	v.saveAsPresetBtn = widget.NewButton(i18n.T(i18n.SaveAsPresetButton), v.onSavePreset)
	v.deletePresetBtn = widget.NewButton(i18n.T(i18n.DeletePresetButton), v.onDeletePreset)

	presetSection := container.NewVBox(
		v.presetsHeader,
		v.presetSelect,
		container.NewGridWithColumns(2, v.loadPresetBtn, v.deletePresetBtn),
		v.saveAsPresetBtn,
		widget.NewSeparator(),
	)

	// --- Оформление ---
	v.paddingSlider = widget.NewSlider(16, 128)
	v.paddingSlider.Step = 4
	v.paddingSlider.SetValue(float64(v.style.Padding))
	v.paddingSlider.OnChanged = func(val float64) {
		v.style.Padding = int(val)
		v.scheduleRender()
	}

	v.fontSlider = widget.NewSlider(10, 24)
	v.fontSlider.Step = 1
	v.fontSlider.SetValue(v.style.FontSize)
	v.fontSlider.OnChanged = func(val float64) {
		v.style.FontSize = val
		v.scheduleRender()
	}

	v.radiusSlider = widget.NewSlider(0, 24)
	v.radiusSlider.Step = 1
	v.radiusSlider.SetValue(float64(v.style.CornerRadius))
	v.radiusSlider.OnChanged = func(val float64) {
		v.style.CornerRadius = int(val)
		v.scheduleRender()
	}

	v.lineNumsCheck = widget.NewCheck(i18n.T(i18n.LineNumbersCheck), func(b bool) {
		v.style.ShowLineNumbers = b
		v.scheduleRender()
	})
	v.lineNumsCheck.SetChecked(v.style.ShowLineNumbers)

	v.windowDotsCheck = widget.NewCheck(i18n.T(i18n.WindowDotsCheck), func(b bool) {
		v.style.ShowWindowDots = b
		v.scheduleRender()
	})
	v.windowDotsCheck.SetChecked(v.style.ShowWindowDots)

	v.shadowCheck = widget.NewCheck(i18n.T(i18n.ShadowCheck), func(b bool) {
		v.style.Shadow = b
		v.scheduleRender()
	})
	v.shadowCheck.SetChecked(v.style.Shadow)

	v.gradientCheck = widget.NewCheck(i18n.T(i18n.GradientCheck), func(b bool) {
		v.style.Gradient = b
		v.scheduleRender()
	})
	v.gradientCheck.SetChecked(v.style.Gradient)

	v.transparentCheck = widget.NewCheck(i18n.T(i18n.TransparentCheck), func(b bool) {
		v.style.Transparent = b
		if b {
			v.gradientCheck.Disable()
		} else {
			v.gradientCheck.Enable()
		}
		v.scheduleRender()
	})
	v.transparentCheck.SetChecked(v.style.Transparent)
	if v.style.Transparent {
		v.gradientCheck.Disable()
	}

	v.appearanceHeader = widget.NewLabelWithStyle(i18n.T(i18n.AppearanceHeader), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v.paddingLabel = widget.NewLabel(i18n.T(i18n.PaddingLabel))
	v.fontLabel = widget.NewLabel(i18n.T(i18n.FontSizeLabel))
	v.radiusLabel = widget.NewLabel(i18n.T(i18n.CornerRadiusLabel))

	styleSection := container.NewVBox(
		v.appearanceHeader,
		v.paddingLabel, v.paddingSlider,
		v.fontLabel, v.fontSlider,
		v.radiusLabel, v.radiusSlider,
		widget.NewSeparator(),
		v.lineNumsCheck,
		v.windowDotsCheck,
		v.shadowCheck,
		v.gradientCheck,
		v.transparentCheck,
	)

	// --- Настройки (язык интерфейса) ---
	v.settingsHeader = widget.NewLabelWithStyle(i18n.T(i18n.SettingsHeader), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v.uiLangLabel = widget.NewLabel(i18n.T(i18n.UILanguageLabel))

	var uiLangNames []string
	for _, info := range i18n.AvailableLanguages {
		uiLangNames = append(uiLangNames, info.Name)
	}
	v.uiLangSelect = widget.NewSelect(uiLangNames, nil)

	var currentUILangName string
	for _, info := range i18n.AvailableLanguages {
		if info.ID == i18n.Current() {
			currentUILangName = info.Name
			break
		}
	}
	v.uiLangSelect.SetSelected(currentUILangName)

	v.uiLangSelect.OnChanged = func(name string) {
		for _, info := range i18n.AvailableLanguages {
			if info.Name == name {
				i18n.SetLanguage(info.ID)
				break
			}
		}
		v.refreshTranslations()
	}

	settingsSection := container.NewVBox(
		widget.NewSeparator(),
		v.settingsHeader,
		v.uiLangLabel,
		v.uiLangSelect,
	)

	return container.NewVScroll(container.NewVBox(presetSection, styleSection, settingsSection))
}

// refreshTranslations обновляет текст всех виджетов при смене языка.
func (v *View) refreshTranslations() {
	// Вкладки
	v.tabEditorItem.Text = i18n.T(i18n.TabEditor)
	v.tabPreviewItem.Text = i18n.T(i18n.TabPreview)
	v.tabs.Refresh()

	// Toolbar
	v.codeLangLabel.SetText(i18n.T(i18n.CodeLanguageLabel))
	v.themeLabel.SetText(i18n.T(i18n.ThemeLabel))
	if v.svc.HasClipboard() {
		v.copyBtn.SetText(i18n.T(i18n.CopyButton))
	} else {
		v.copyBtn.SetText(i18n.T(i18n.CopyNoClipboardButton))
	}
	v.saveBtn.SetText(i18n.T(i18n.SaveButton))

	// Presets
	v.presetsHeader.SetText(i18n.T(i18n.PresetsHeader))
	v.loadPresetBtn.SetText(i18n.T(i18n.LoadPresetButton))
	v.saveAsPresetBtn.SetText(i18n.T(i18n.SaveAsPresetButton))
	v.deletePresetBtn.SetText(i18n.T(i18n.DeletePresetButton))

	// Appearance
	v.appearanceHeader.SetText(i18n.T(i18n.AppearanceHeader))
	v.paddingLabel.SetText(i18n.T(i18n.PaddingLabel))
	v.fontLabel.SetText(i18n.T(i18n.FontSizeLabel))
	v.radiusLabel.SetText(i18n.T(i18n.CornerRadiusLabel))

	v.lineNumsCheck.Text = i18n.T(i18n.LineNumbersCheck)
	v.lineNumsCheck.Refresh()
	v.windowDotsCheck.Text = i18n.T(i18n.WindowDotsCheck)
	v.windowDotsCheck.Refresh()
	v.shadowCheck.Text = i18n.T(i18n.ShadowCheck)
	v.shadowCheck.Refresh()
	v.gradientCheck.Text = i18n.T(i18n.GradientCheck)
	v.gradientCheck.Refresh()
	v.transparentCheck.Text = i18n.T(i18n.TransparentCheck)
	v.transparentCheck.Refresh()

	// Settings
	v.settingsHeader.SetText(i18n.T(i18n.SettingsHeader))
	v.uiLangLabel.SetText(i18n.T(i18n.UILanguageLabel))

	// Status bar и превью (обновляет статусную строку на новом языке)
	v.refreshPreview()
}

// --- Пресеты ---

func (v *View) reloadPresets() {
	cfg, err := v.svc.Config()
	if err != nil {
		return
	}
	v.presetNames = cfg.Names()
	v.presetSelect.Options = v.presetNames
	v.presetSelect.Refresh()
	if len(v.presetNames) == 0 {
		v.presetSelect.ClearSelected()
	}
}

func (v *View) onLoadPreset() {
	name := v.presetSelect.Selected
	if name == "" {
		dialog.ShowInformation("CodePic", i18n.T(i18n.SelectPresetMessage), v.window)
		return
	}
	cfg, err := v.svc.Config()
	if err != nil {
		dialog.ShowError(err, v.window)
		return
	}
	style, err := cfg.GetPreset(name)
	if err != nil {
		dialog.ShowError(err, v.window)
		return
	}
	v.style = style
	v.lastPreset = name
	v.applyStyleToUI()
	v.scheduleRender()
	v.status.SetText(i18n.Tf(i18n.PresetLoadedFormat, name))
}

func (v *View) onSavePreset() {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder(i18n.T(i18n.PresetNamePlaceholder))

	items := []*widget.FormItem{
		widget.NewFormItem(i18n.T(i18n.PresetNameLabel), nameEntry),
	}

	d := dialog.NewForm(i18n.T(i18n.SavePresetDialogTitle), i18n.T(i18n.SaveAction), i18n.T(i18n.CancelAction), items, func(ok bool) {
		if !ok {
			return
		}
		name := nameEntry.Text
		if name == "" {
			dialog.ShowInformation("CodePic", i18n.T(i18n.PresetNameEmptyMessage), v.window)
			return
		}
		if _, err := v.svc.AddPreset(name, v.style); err != nil {
			dialog.ShowError(err, v.window)
			return
		}
		v.reloadPresets()
		v.presetSelect.SetSelected(name)
		v.lastPreset = name
		v.status.SetText(i18n.Tf(i18n.PresetSavedFormat, name))
	}, v.window)
	d.Resize(fyne.NewSize(500, 200))
	d.Show()
}

func (v *View) onDeletePreset() {
	name := v.presetSelect.Selected
	if name == "" {
		dialog.ShowInformation("CodePic", i18n.T(i18n.SelectPresetMessage), v.window)
		return
	}
	dialog.ShowConfirm(
		i18n.T(i18n.DeletePresetDialogTitle),
		i18n.Tf(i18n.DeletePresetConfirmFormat, name),
		func(ok bool) {
			if !ok {
				return
			}
			if _, err := v.svc.RemovePreset(name); err != nil {
				dialog.ShowError(err, v.window)
				return
			}
			v.reloadPresets()
			if v.lastPreset == name {
				v.lastPreset = ""
				v.presetSelect.ClearSelected()
			}
			v.status.SetText(i18n.Tf(i18n.PresetDeletedFormat, name))
		},
		v.window,
	)
}

func (v *View) applyStyleToUI() {
	for name, id := range v.themeIDByName {
		if id == v.style.ThemeID {
			v.themeSelect.SetSelected(name)
			break
		}
	}
	v.paddingSlider.SetValue(float64(v.style.Padding))
	v.fontSlider.SetValue(v.style.FontSize)
	v.radiusSlider.SetValue(float64(v.style.CornerRadius))
	v.lineNumsCheck.SetChecked(v.style.ShowLineNumbers)
	v.windowDotsCheck.SetChecked(v.style.ShowWindowDots)
	v.shadowCheck.SetChecked(v.style.Shadow)
	v.gradientCheck.SetChecked(v.style.Gradient)
	v.transparentCheck.SetChecked(v.style.Transparent)
	if v.style.Transparent {
		v.gradientCheck.Disable()
	} else {
		v.gradientCheck.Enable()
	}
}

// --- Рендер ---

func (v *View) scheduleRender() {
	if v.debounce != nil {
		v.debounce.Stop()
	}
	v.debounce = time.AfterFunc(debounceDelay, func() {
		fyne.Do(func() { v.refreshPreview() })
	})
}

func (v *View) refreshPreview() {
	code := v.editor.Text
	if code == "" {
		v.status.SetText(i18n.T(i18n.EnterCodeForPreview))
		return
	}
	img, err := v.svc.RenderPreview(code, v.currentLang, v.style)
	if err != nil {
		v.status.SetText(i18n.Tf(i18n.RenderErrorFormat, err))
		return
	}
	v.preview.Image = img
	v.preview.Refresh()
	v.status.SetText(i18n.Tf(i18n.StatusFormat, v.svc.DetectLanguage(code), v.style.ThemeID))
}

// --- Действия ---

func (v *View) onCopy() {
	if !v.svc.HasClipboard() {
		dialog.ShowInformation("CodePic", i18n.T(i18n.ClipboardUnavailable), v.window)
		return
	}
	if err := v.svc.CopyToClipboard(v.editor.Text, v.currentLang, v.style); err != nil {
		dialog.ShowError(err, v.window)
		return
	}
	dialog.ShowInformation("CodePic", i18n.T(i18n.ImageCopied), v.window)
}

func (v *View) onSave() {
	home, _ := os.UserHomeDir()
	startURI := storage.NewFileURI(home)
	startLister, _ := storage.ListerForURI(startURI)

	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil || w == nil {
			return
		}
		defer w.Close()
		img, rerr := v.svc.RenderPreview(v.editor.Text, v.currentLang, v.style)
		if rerr != nil {
			dialog.ShowError(rerr, v.window)
			return
		}
		if encErr := png.Encode(w, img); encErr != nil {
			dialog.ShowError(encErr, v.window)
			return
		}
		v.status.SetText(i18n.Tf(i18n.SavedFormat, w.URI().Path()))
	}, v.window)

	d.SetFileName("codepic.png")
	if startLister != nil {
		d.SetLocation(startLister)
	}
	d.Resize(fyne.NewSize(900, 600))
	d.Show()
}