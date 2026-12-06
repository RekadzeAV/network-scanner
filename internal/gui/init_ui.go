package gui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"network-scanner/internal/devicecontrol"
)

// initUI инициализирует весь UI приложения.
func (a *App) initUI() {
	// Инициализация UI сканирования и результатов
	a.initScanUI()

	// Создание вкладки сканирования
	scanTabContent := a.buildScanTabContent()

	// Вкладка топологии
	a.topologyText = widget.NewRichText()
	a.topologyText.Wrapping = fyne.TextWrapWord
	a.topologyText.ParseMarkdown("## Топология сети\n\nСначала выполните сканирование, затем нажмите **Построить топологию**.")
	a.topologyScroll = container.NewScroll(a.topologyText)
	a.topologyScroll.SetMinSize(fyne.NewSize(0, 250))
	a.topologyGraphStatus = widget.NewLabel("Интерактивная карта: нет данных")
	a.topologyGraphStatus.Wrapping = fyne.TextWrapWord
	a.topologySearchEntry = widget.NewEntry()
	a.topologySearchEntry.SetPlaceHolder("Поиск узла (IP / hostname / MAC)")
	a.topologyTypeFilterSel = widget.NewSelect([]string{"all", "router", "switch", "host", "unknown"}, nil)
	a.topologyTypeFilterSel.SetSelected("all")
	a.topologyConfidenceFilterSel = widget.NewSelect([]string{"all", "high", "medium", "low"}, nil)
	a.topologyConfidenceFilterSel.SetSelected("all")
	a.topologyResetMapBtn = widget.NewButtonWithIcon("Сброс карты", iconRestore(), nil)
	a.topologyZoomInBtn = widget.NewButtonWithIcon("+", iconAdd(), func() {
		a.zoomTopologyBy(topoZoomStep)
	})
	a.topologyZoomOutBtn = widget.NewButtonWithIcon("−", iconRemove(), func() {
		a.zoomTopologyBy(-topoZoomStep)
	})
	a.topologyGraphBox = container.NewWithoutLayout()
	a.topologyGraphBox.Resize(fyne.NewSize(1200, 800))
	a.topologyViewport = newTopologyViewport(a.topologyGraphBox)
	a.topologyGraphScroll = container.NewScroll(a.topologyViewport)
	a.topologyGraphScroll.SetMinSize(fyne.NewSize(0, 240))
	a.topologyImage = canvas.NewImageFromResource(nil)
	a.topologyImage.FillMode = canvas.ImageFillContain
	a.topologyImage.SetMinSize(fyne.NewSize(0, 200))
	a.topologyImgBox = container.NewStack(a.topologyImage)
	a.topologyImgScroll = container.NewScroll(a.topologyImgBox)
	a.zoomSelect = widget.NewSelect([]string{"Fit", "100%", "150%", "200%"}, nil)
	a.zoomSelect.SetSelected("Fit")
	a.refreshPreviewBtn = widget.NewButtonWithIcon("Обновить превью", iconRefresh(), nil)
	a.refreshPreviewBtn.Disable()
	a.openPreviewBtn = widget.NewButtonWithIcon("Открыть PNG", iconFullScreen(), nil)
	a.openPreviewBtn.Disable()
	a.topologyStatus = widget.NewLabel("Топология не построена")
	a.topologyStatus.Wrapping = fyne.TextWrapWord
	a.snmpStageLabel = widget.NewLabel("")
	a.snmpStageLabel.Wrapping = fyne.TextWrapWord
	a.snmpStageLabel.Hide()
	a.snmpProgress = widget.NewProgressBar()
	a.snmpProgress.Hide()

	topologyControls := container.NewVBox(
		a.buildToolCard("Подключение (SNMP)", iconSettings(),
			container.NewVBox(
				container.NewBorder(nil, nil, widget.NewLabel("Community (через запятую):"), nil, a.snmpCommEntry),
				container.NewBorder(nil, nil, widget.NewLabel("Timeout (сек):"), nil, a.snmpTimeoutEnt),
				container.NewHBox(a.buildTopoBtn, a.stopTopoBtn, a.saveTopoBtn),
			),
		),
		a.buildToolCard("Отчёты и превью", iconSave(),
			container.NewVBox(
				container.NewHBox(a.copyPerfBtn, a.savePerfBtn),
				container.NewHBox(widget.NewLabel("Масштаб превью:"), a.zoomSelect, a.refreshPreviewBtn),
				a.openPreviewBtn,
			),
		),
		a.buildToolCard("Интерактивная карта", iconTopology(),
			container.NewVBox(
				container.NewHBox(
					a.topologyZoomOutBtn,
					a.topologyZoomInBtn,
					a.topologyResetMapBtn,
				),
				a.topologySearchEntry,
				container.NewHBox(
					widget.NewLabel("Тип:"), a.topologyTypeFilterSel,
					widget.NewLabel("Уверенность:"), a.topologyConfidenceFilterSel,
				),
				a.topologyGraphStatus,
			),
		),
		a.snmpStageLabel,
		a.snmpProgress,
		a.topologyStatus,
	)
	a.topologyControlsScroll = container.NewVScroll(topologyControls)
	// N-05: панель управления — в правой колонке, а не над картой: карта
	// получает всю высоту вкладки (критерий аудита: карта ≥50% высоты).
	a.topologyControlsScroll.SetMinSize(fyne.NewSize(280, 0))
	a.topologyMainSplit = container.NewVSplit(a.topologyGraphScroll, a.topologyScroll)
	a.topologyMainSplit.Offset = 0.55
	a.topologyControlsSplit = container.NewHSplit(a.topologyMainSplit, a.topologyControlsScroll)
	a.topologyControlsSplit.Offset = 0.72
	topologyTabContent := a.topologyControlsSplit
	a.toolsHostEntry = widget.NewEntry()
	a.toolsHostEntry.SetPlaceHolder("Хост или IP")
	a.toolsPingCountEnt = widget.NewEntry()
	a.toolsPingCountEnt.SetText("4")
	a.toolsTimeoutEnt = widget.NewEntry()
	a.toolsTimeoutEnt.SetText("60")
	a.toolsTraceHopsEnt = widget.NewEntry()
	a.toolsTraceHopsEnt.SetText("30")
	a.toolsDNSResolverEnt = widget.NewEntry()
	a.toolsDNSResolverEnt.SetPlaceHolder("DNS сервер (опционально, например 1.1.1.1:53)")
	a.toolsWOLMacEntry = widget.NewEntry()
	a.toolsWOLMacEntry.SetPlaceHolder("MAC для Wake-on-LAN (например aa:bb:cc:dd:ee:ff)")
	a.toolsWOLBcastEntry = widget.NewEntry()
	a.toolsWOLBcastEntry.SetPlaceHolder("Broadcast (опционально, например 192.168.1.255:9)")
	a.toolsWOLIfaceEntry = widget.NewEntry()
	a.toolsWOLIfaceEntry.SetPlaceHolder("Интерфейс (опц., если broadcast пуст)")
	a.toolsAuditMinSeveritySel = widget.NewSelect([]string{"all", "critical", "high", "medium", "low"}, func(_ string) {
		a.saveScanSettings()
	})
	a.toolsAuditMinSeveritySel.SetSelected("low")
	a.toolsDeviceTargetEntry = widget.NewEntry()
	a.toolsDeviceTargetEntry.SetPlaceHolder("Device target URL (например http://192.168.1.1)")
	a.toolsDeviceVendorEntry = widget.NewSelect(deviceControlVendors, func(_ string) {
		a.saveScanSettings()
	})
	a.toolsDeviceVendorEntry.SetSelected(devicecontrol.VendorGenericHTTP)
	a.toolsDeviceUserEntry = widget.NewEntry()
	a.toolsDeviceUserEntry.SetPlaceHolder("Username (опционально)")
	a.toolsDevicePassEntry = widget.NewPasswordEntry()
	a.toolsDevicePassEntry.SetPlaceHolder("Password (опционально)")
	a.toolsPingBtn = widget.NewButtonWithIcon("Ping", iconRefresh(), nil)
	a.toolsTraceBtn = widget.NewButtonWithIcon("Traceroute", iconRoute(), nil)
	a.toolsDNSBtn = widget.NewButtonWithIcon("DNS", iconSearch(), nil)
	a.toolsWhoisBtn = widget.NewButtonWithIcon("Whois", iconAccount(), nil)
	a.toolsWiFiBtn = widget.NewButtonWithIcon("Wi-Fi", iconDevice(), nil)
	a.toolsAuditBtn = widget.NewButtonWithIcon("Аудит портов", iconInspect(), nil)
	a.toolsRiskBtn = widget.NewButtonWithIcon("Risk Signatures", iconSecurity(), nil)
	a.toolsWOLBtn = widget.NewButtonWithIcon("Wake-on-LAN", iconScan(), nil)
	a.toolsDeviceStatusBtn = widget.NewButtonWithIcon("Device Status", iconInfo(), nil)
	a.toolsDeviceRebootBtn = widget.NewButtonWithIcon("Device Reboot", iconRefresh(), nil)
	a.toolsDeviceRebootBtn.Importance = widget.DangerImportance
	a.toolsOutput = widget.NewRichText()
	a.toolsOutput.Wrapping = fyne.TextWrapWord
	a.toolsOutput.ParseMarkdown("Введите хост/IP и выберите инструмент.")
	a.operationsOutput = widget.NewRichText()
	a.operationsOutput.Wrapping = fyne.TextWrapWord
	a.operationsOutput.ParseMarkdown("### Operations Center\n\nИстория операций появится после запуска задач.")
	a.operationsSelectMap = make(map[string]string)
	a.operationsSelect = widget.NewSelect([]string{}, func(value string) {
		if a == nil {
			return
		}
		id := strings.TrimSpace(a.operationsSelectMap[strings.TrimSpace(value)])
		a.selectedOperationID = id
		a.refreshOperationActionsState()
	})
	a.operationsSelect.PlaceHolder = "Выберите операцию"
	a.operationsRetryBtn = widget.NewButtonWithIcon("Retry", iconRefresh(), func() {
		id := strings.TrimSpace(a.selectedOperationID)
		if id == "" || a.operations == nil {
			return
		}
		if _, ok := a.operations.Retry(id); !ok {
			a.setStatus("Retry недоступен для выбранной операции")
			return
		}
		a.setStatusToast("Операция отправлена в retry")
	})
	a.operationsCancelBtn = widget.NewButtonWithIcon("Cancel", iconCancel(), func() {
		id := strings.TrimSpace(a.selectedOperationID)
		if id == "" || a.operations == nil {
			return
		}
		if !a.operations.Cancel(id) {
			a.setStatus("Cancel недоступен для выбранной операции")
			return
		}
		a.setStatusToast("Операция отменена")
	})
	a.operationsRetryBtn.Disable()
	a.operationsCancelBtn.Disable()
	a.toolsOutputScroll = container.NewScroll(a.toolsOutput)
	a.toolsOutputScroll.SetMinSize(fyne.NewSize(0, 280))
	a.operationsOutputScroll = container.NewScroll(a.operationsOutput)
	a.operationsOutputScroll.SetMinSize(fyne.NewSize(0, 120))
	a.toolsControlsScroll = container.NewVScroll(container.NewVBox(
		// --- Карточка «Сетевые утилиты» ---
		a.buildToolCard("Сетевые утилиты", iconSettings(),
			container.NewVBox(
				container.NewBorder(nil, nil, widget.NewLabel("Хост/IP:"), nil, a.toolsHostEntry),
				container.NewGridWithColumns(3,
					a.toolsPingBtn, a.toolsTraceBtn, a.toolsDNSBtn,
					a.toolsWhoisBtn, a.toolsWiFiBtn,
				),
				container.NewGridWithColumns(2,
					widget.NewLabel("Ping пакетов:"), a.toolsPingCountEnt,
					widget.NewLabel("Таймаут (сек):"), a.toolsTimeoutEnt,
					widget.NewLabel("Хопы Traceroute:"), a.toolsTraceHopsEnt,
					widget.NewLabel("DNS-резолвер:"), a.toolsDNSResolverEnt,
				),
			),
		),
		// --- Карточка «Wake-on-LAN» ---
		a.buildToolCard("Wake-on-LAN", iconScan(),
			container.NewVBox(
				a.toolsWOLMacEntry,
				a.toolsWOLBcastEntry,
				a.toolsWOLIfaceEntry,
				a.toolsWOLBtn,
			),
		),
		// --- Карточка «Управление устройством» ---
		a.buildToolCard("Управление устройством (HTTP API)", iconDevice(),
			container.NewVBox(
				a.toolsDeviceTargetEntry,
				a.toolsDeviceVendorEntry,
				widget.NewLabel("Профили: generic-http -> /api/{status|reboot}; tp-link-http -> /api/system/{status|reboot}."),
				container.NewGridWithColumns(2, a.toolsDeviceUserEntry, a.toolsDevicePassEntry),
				container.NewGridWithColumns(2, a.toolsDeviceStatusBtn, a.toolsDeviceRebootBtn),
			),
		),
		// --- Карточка «Аудит и риски» ---
		a.buildToolCard("Аудит и риски", iconSecurity(),
			container.NewVBox(
				container.NewGridWithColumns(2,
					widget.NewLabel("Мин. серьёзность аудита:"), a.toolsAuditMinSeveritySel,
				),
				container.NewGridWithColumns(2, a.toolsAuditBtn, a.toolsRiskBtn),
			),
		),
	))
	a.toolsControlsScroll.SetMinSize(fyne.NewSize(0, 200))
	a.operationsHeaderGrid = container.New(layout.NewGridLayoutWithColumns(2),
		widget.NewLabel("Операции:"),
		a.operationsSelect,
		a.operationsRetryBtn,
		a.operationsCancelBtn,
	)
	toolsUpper := container.NewVBox(
		a.toolsControlsScroll,
		container.NewVBox(
			a.operationsHeaderGrid,
			a.operationsOutputScroll,
		),
	)
	a.toolsTabMainSplit = container.NewVSplit(toolsUpper, a.toolsOutputScroll)
	a.toolsTabMainSplit.Offset = 0.40
	toolsTabContent := a.toolsTabMainSplit

	a.mainTabs = container.NewAppTabs(
		container.NewTabItem("Сканирование", scanTabContent),
		container.NewTabItem("Топология", topologyTabContent),
		container.NewTabItem("Инструменты", toolsTabContent),
	)
	a.mainTabs.OnSelected = func(item *container.TabItem) {
		if item != nil && item.Text == "Сканирование" {
			a.renderScanResultsView()
		}
	}

	scanGroup := container.NewHBox(
		widget.NewButtonWithIcon("Сканирование", iconScan(), func() {
			if a.scanCtrl != nil {
				a.scanCtrl.StartScan(a.scanResults)
			}
		}),
		widget.NewButtonWithIcon("Стоп", iconStop(), func() {
			if a.scanCtrl != nil {
				a.scanCtrl.StopScan()
			}
		}),
	)
	// N-03: убран висячий separator в начале группы (пустая черта слева).
	// N-04: кнопка «Сброс UI» удалена — действие дублировалось с «Сброс панелей»
	// (viewGroup) и пунктом меню «Сброс панелей (Ctrl+Shift+L)» (ui_helpers.go).
	// Единая лексика для одного действия — три точки входа, одна подпись.
	outputGroup := container.NewHBox(
		a.makeFullscreenToggleBtn(),
		widget.NewSeparator(),
		widget.NewButtonWithIcon("Сохранить", iconSave(), func() {
			a.saveResults()
		}),
		widget.NewButtonWithIcon("Топология", iconTopology(), func() {
			if a.topoCtrl != nil {
				a.topoCtrl.BuildTopology(a.scanResults, a.myWindow)
			}
		}),
	)
	viewGroup := container.NewHBox(
		widget.NewButtonWithIcon("Сброс панелей", iconRestore(), func() {
			if a.settingsMgr != nil {
				a.settingsMgr.ResetUIPanelLayoutWithFeedback(a.scanTabMainSplit, a.topologyMainSplit, a.toolsTabMainSplit, a.myWindow)
			}
		}),
	)
	a.mainToolbar = container.NewHBox(
		scanGroup,
		widget.NewSeparator(),
		outputGroup,
		widget.NewSeparator(),
		viewGroup,
	)
	a.mainToolbar.Show()

	// Тулбар в горизонтальном скролле: на узких окнах (перетаскивание,
	// оконный режим после выхода из fullscreen) кнопки не обрезаются, а
	// скроллятся. На широких — скролл не нужен, но и не вредит.
	a.mainToolbar = container.NewHScroll(a.mainToolbar)

	// P1-5: глобальный статус-бар внизу окна (виден на всех вкладках).
	a.statusLabel = widget.NewLabel(statusDefaultText)
	a.scanProgressLabel = widget.NewLabel("")
	a.scanProgressLabel.Truncation = fyne.TextTruncateClip
	a.layoutStatusLabel = widget.NewLabel("")
	a.layoutStatusLabel.Truncation = fyne.TextTruncateClip
	// RD-FBK-03: отмена скана прямо из зоны прогресса статус-бара.
	a.cancelScanBtn = widget.NewButtonWithIcon("Отмена", iconStop(), func() {
		if a.scanCtrl != nil {
			a.scanCtrl.StopScan()
		}
	})
	a.cancelScanBtn.Disable()
	statusBar := container.NewBorder(nil, nil, a.statusLabel, a.layoutStatusLabel,
		container.NewHBox(a.scanProgressLabel, a.cancelScanBtn))

	// Обёртка: тулбар + табы + статус-бар
	mainContent := container.NewBorder(
		a.mainToolbar, // top
		statusBar,     // bottom
		nil,           // leading
		nil,           // trailing
		a.mainTabs,    // center
	)

	a.myWindow.SetContent(mainContent)
	// Ultrawide (34"+): контент центрируется в коридоре максимальной ширины,
	// иначе формы и таблицы растягиваются на весь экран и уходят за границы.
	a.wrapContentMaxWidth()
	a.setPortRangeControlsEnabled(a.scanTCPPortsCheck.Checked)
	a.refreshAutoProfileStateLabel()
	a.startResultsLayoutWatcher()
	a.startOperationsWatcher()
}
