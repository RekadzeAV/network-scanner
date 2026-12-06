package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"network-scanner/internal/gui/errors"
	"network-scanner/internal/logger"
	"network-scanner/internal/network"
	"network-scanner/internal/scanner"
	scand "network-scanner/internal/scanner/daemon"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// Состояния области результатов. Значения совпадают с константами пакета gui
// (resultsStateIdle/Scanning/Done/Stopped/Timeout): пакет controller не может
// импортировать gui (циклическая зависимость), поэтому значения дублируются,
// а человекочитаемый текст подписи формирует сторона gui.
const (
	largeSubnetWarnHostGUI = 512
	maxScanThreadsGUI      = 512
	resultsStateScanning   = "scanning"
	resultsStateStopped    = "stopped"
)

// ScanUI предоставляет доступ к виджетам сканирования.
type ScanUI struct {
	NetworkEntry         *widget.Entry
	PortRangeEntry       *widget.Entry
	TimeoutEntry         *widget.Entry
	ThreadsEntry         *widget.Entry
	ScanUDPCheck         *widget.Check
	ScanBannersCheck     *widget.Check
	ScanOSActiveCheck    *widget.Check
	ScanVerboseLogsCheck *widget.Check
	ScanTCPPortsCheck    *widget.Check
	AutoProfileCheck     *widget.Check
	StatusLabel          *widget.Label
	RecommendedBadge     *canvas.Text
	PresetQuickBtn       *widget.Button
	PresetBalBtn         *widget.Button
	PresetDeepBtn        *widget.Button
	RecommendedBtn       *widget.Button

	// Дополнительные виджеты для полного контроля
	ScanButton         *widget.Button
	StopButton         *widget.Button
	CancelScanBtn      *widget.Button
	StageLabel         *widget.Label
	ProgressBar        *widget.ProgressBar
	ResultsStateLabel  *widget.Label
	CopyDiagnosticsBtn *widget.Button
	SaveDiagnosticsBtn *widget.Button
	MainToolbar        fyne.CanvasObject
	Window             fyne.Window
}

// ScanController управляет логикой сканирования и настройками.
type ScanController struct {
	app        fyne.App
	ui         *ScanUI
	errHandler *errors.ErrorHandler
	runner     *scand.Runner
	results    []interface{}
	actions    ScanActions
}

// ScanActions интерфейс для сложных операций, которые остаются в App
type ScanActions interface {
	ApplyScanRunStart(autoProfileNote string)
	ObserveScanRunner(runner *scand.Runner, startTime time.Time, timeout time.Duration)
	RenderScanResultsView()
	SetResultsState(state string, found int)
	ConfirmLargeScanBypass() bool
	SetConfirmLargeScanBypass(val bool)
}

// NewScanController создает контроллер.
func NewScanController(app fyne.App, ui *ScanUI, actions ScanActions) *ScanController {
	return &ScanController{
		app:        app,
		ui:         ui,
		errHandler: errors.NewErrorHandler("scan"),
		actions:    actions,
	}
}

// LoadSettings загружает настройки из Preferences в UI.
func (c *ScanController) LoadSettings() {
	if c.app == nil || c.ui == nil {
		return
	}
	defer c.errHandler.HandlePanic(nil)

	p := c.app.Preferences()
	if c.ui.NetworkEntry != nil {
		if v := p.String("scan.network"); v != "" {
			c.ui.NetworkEntry.SetText(v)
		}
	}
	if c.ui.PortRangeEntry != nil {
		if v := p.String("scan.port_range"); v != "" {
			c.ui.PortRangeEntry.SetText(v)
		}
	}
	if c.ui.TimeoutEntry != nil {
		if v := p.String("scan.timeout_sec"); v != "" {
			c.ui.TimeoutEntry.SetText(v)
		}
	}
	if c.ui.ThreadsEntry != nil {
		if v := p.String("scan.threads"); v != "" {
			c.ui.ThreadsEntry.SetText(v)
		}
	}
	// Сохраняем текущее состояние UI, если Preference отсутствует (пустая строка)
	if c.ui.ScanUDPCheck != nil {
		if v := p.String("scan.udp"); v != "" {
			c.ui.ScanUDPCheck.SetChecked(v == "true")
		}
	}
	if c.ui.ScanBannersCheck != nil {
		if v := p.String("scan.grab_banners"); v != "" {
			c.ui.ScanBannersCheck.SetChecked(v == "true")
		}
	}
	if c.ui.ScanOSActiveCheck != nil {
		if v := p.String("scan.os_detect_active"); v != "" {
			c.ui.ScanOSActiveCheck.SetChecked(v == "true")
		}
	}
	if c.ui.ScanVerboseLogsCheck != nil {
		if v := p.String("scan.verbose_port_logs"); v != "" {
			c.ui.ScanVerboseLogsCheck.SetChecked(v == "true")
		}
	}
	if c.ui.ScanTCPPortsCheck != nil {
		tcpPref := p.String("scan.scan_tcp_ports")
		// Пустой pref означает «по умолчанию включено» (семантика по умолчанию true)
		c.ui.ScanTCPPortsCheck.SetChecked(tcpPref == "" || tcpPref == "true")
	}
	if c.ui.AutoProfileCheck != nil {
		autoPref := p.String("scan.auto_profile")
		// Пустой pref означает «по умолчанию включено» (семантика по умолчанию true)
		c.ui.AutoProfileCheck.SetChecked(autoPref == "" || autoPref == "true")
	}
}

// SaveSettings сохраняет текущие значения UI в Preferences.
func (c *ScanController) SaveSettings() {
	if c.app == nil || c.ui == nil {
		return
	}
	p := c.app.Preferences()
	p.SetString("scan.network", c.ui.NetworkEntry.Text)
	p.SetString("scan.port_range", c.ui.PortRangeEntry.Text)
	p.SetString("scan.timeout_sec", c.ui.TimeoutEntry.Text)
	p.SetString("scan.threads", c.ui.ThreadsEntry.Text)
	if c.ui.ScanUDPCheck.Checked {
		p.SetString("scan.udp", "true")
	} else {
		p.SetString("scan.udp", "false")
	}
	if c.ui.ScanBannersCheck != nil {
		if c.ui.ScanBannersCheck.Checked {
			p.SetString("scan.grab_banners", "true")
		} else {
			p.SetString("scan.grab_banners", "false")
		}
	}
	if c.ui.ScanOSActiveCheck != nil {
		if c.ui.ScanOSActiveCheck.Checked {
			p.SetString("scan.os_detect_active", "true")
		} else {
			p.SetString("scan.os_detect_active", "false")
		}
	}
	if c.ui.ScanVerboseLogsCheck != nil {
		if c.ui.ScanVerboseLogsCheck.Checked {
			p.SetString("scan.verbose_port_logs", "true")
		} else {
			p.SetString("scan.verbose_port_logs", "false")
		}
	}
	if c.ui.ScanTCPPortsCheck != nil {
		if c.ui.ScanTCPPortsCheck.Checked {
			p.SetString("scan.scan_tcp_ports", "true")
		} else {
			p.SetString("scan.scan_tcp_ports", "false")
		}
	}
	if c.ui.AutoProfileCheck != nil {
		if c.ui.AutoProfileCheck.Checked {
			p.SetString("scan.auto_profile", "true")
		} else {
			p.SetString("scan.auto_profile", "false")
		}
	}
}

// setResultsState сообщает переход состояния результатов в App (N-09).
// Если actions не подключён (тесты/частичная инициализация), деградируем до
// прямой записи в подпись.
func (c *ScanController) setResultsState(state string) {
	if c.actions != nil {
		c.actions.SetResultsState(state, -1)
		return
	}
	if c.ui != nil && c.ui.ResultsStateLabel != nil {
		c.ui.ResultsStateLabel.SetText(state)
		c.ui.ResultsStateLabel.Refresh()
	}
}

// StartScan запускает сканирование сети
func (c *ScanController) StartScan(results []scanner.Result) {
	logger.LogDebug("[StartScan] Начало, results len=%d", len(results))
	defer func() {
		if rec := recover(); rec != nil {
			logger.LogError(fmt.Errorf("PANIC в StartScan: %v", rec), "StartScan")
		}
	}()

	c.results = make([]interface{}, len(results))
	for i, r := range results {
		c.results[i] = r
	}
	scanStartTime := time.Now()
	logger.Log("Запуск сканирования из GUI")
	logger.LogDebug("Пользователь нажал кнопку 'Запустить сканирование'")

	// Определяем сеть
	networkStr := c.ui.NetworkEntry.Text
	logger.LogDebug("[StartScan] networkEntry.Text='%s'", networkStr)
	if networkStr == "" {
		logger.Log("Автоматическое определение сети...")
		logger.LogDebug("Поле сети пустое, начинаем автоматическое определение")
		detectStartTime := time.Now()
		var err error
		networkStr, err = network.DetectLocalNetwork()
		detectDuration := time.Since(detectStartTime)
		if err != nil {
			logger.LogError(err, "Определение сети в GUI")
			logger.LogDebug("Автоматическое определение сети завершилось ошибкой за %v", detectDuration)
			if c.ui.Window != nil {
				dialog.ShowError(fmt.Errorf("не удалось определить сеть: %v", err), c.ui.Window)
			}
			return
		}
		c.ui.NetworkEntry.SetText(networkStr)
		logger.Log("Определена сеть: %s (определение заняло %v)", networkStr, detectDuration)
		logger.LogDebug("Автоматическое определение сети завершено успешно")
	} else {
		logger.Log("Использована указанная сеть: %s", networkStr)
		logger.LogDebug("Сеть указана пользователем в поле ввода")
	}
	if c.actions == nil {
		logger.LogError(fmt.Errorf("actions nil — сканирование отменено"), "StartScan")
		return
	}
	if hosts, err := network.EstimateHostCount(networkStr); err == nil && hosts >= largeSubnetWarnHostGUI && !c.actions.ConfirmLargeScanBypass() {
		// S-03: диалог подтверждения показывает не только число хостов, но и
		// оценку времени по текущим параметрам (порты/потоки/таймаут).
		threadsText := ""
		if c.ui.ThreadsEntry != nil {
			threadsText = strings.TrimSpace(c.ui.ThreadsEntry.Text)
		}
		portRangeText := ""
		if c.ui.PortRangeEntry != nil {
			portRangeText = strings.TrimSpace(c.ui.PortRangeEntry.Text)
		}
		timeoutText := ""
		if c.ui.TimeoutEntry != nil {
			timeoutText = strings.TrimSpace(c.ui.TimeoutEntry.Text)
		}
		scanTCP := true
		if c.ui.ScanTCPPortsCheck != nil {
			scanTCP = c.ui.ScanTCPPortsCheck.Checked
		}
		scanUDP := c.ui.ScanUDPCheck != nil && c.ui.ScanUDPCheck.Checked
		eta := estimateScanUITimeout(networkStr, portRangeText, timeoutText, threadsText, scanTCP, scanUDP)
		dialog.NewConfirm(
			"Предупреждение о крупной подсети",
			fmt.Sprintf("Подсеть %s содержит примерно %d хостов.\nОриентировочная длительность: до %s.\nСканирование может занять продолжительное время и повлиять на отзывчивость интерфейса.\n\nПродолжить?", networkStr, hosts, formatDurationMMSS(eta)),
			func(ok bool) {
				if !ok {
					c.ui.StatusLabel.SetText("Сканирование отменено пользователем")
					return
				}
				c.actions.SetConfirmLargeScanBypass(true)
				c.StartScan(results)
			},
			c.ui.Window,
		).Show()
		return
	}
	c.actions.SetConfirmLargeScanBypass(false)
	logger.LogDebug("[StartScan] Проверка threads")
	if c.ui.ThreadsEntry != nil {
		rawThreads := strings.TrimSpace(c.ui.ThreadsEntry.Text)
		threads := 50 // Значение по умолчанию
		if v, err := strconv.Atoi(rawThreads); err == nil {
			if v > 0 {
				threads = v
			} else {
				// Установка корректного значения вместо 0 или отрицательного числа
				c.ui.ThreadsEntry.SetText("1")
				threads = 1
				if c.ui.StatusLabel != nil {
					c.ui.StatusLabel.SetText("Параметр threads скорректирован до 1")
				}
			}
		} else if rawThreads == "" {
			// Заполнение пустого поля значением по умолчанию
			c.ui.ThreadsEntry.SetText("50")
		}
		if threads > maxScanThreadsGUI {
			c.ui.ThreadsEntry.SetText(strconv.Itoa(maxScanThreadsGUI))
			if c.ui.StatusLabel != nil {
				c.ui.StatusLabel.SetText(fmt.Sprintf("Параметр threads скорректирован до %d", maxScanThreadsGUI))
			}
		}
	}
	logger.LogDebug("[StartScan] Применение autoProfile")
	autoProfileEnabled := true
	autoProfileNote := ""
	if c.ui.AutoProfileCheck != nil {
		autoProfileEnabled = c.ui.AutoProfileCheck.Checked
	}
	if autoProfileEnabled {
		portRange := ""
		if c.ui.PortRangeEntry != nil {
			portRange = strings.TrimSpace(c.ui.PortRangeEntry.Text)
		}
		threadsForProfile := 50
		if c.ui.ThreadsEntry != nil {
			if v, err := strconv.Atoi(strings.TrimSpace(c.ui.ThreadsEntry.Text)); err == nil && v > 0 {
				threadsForProfile = v
			}
		}
		profilePortRange, profileThreads, profileNote := autoScanProfile(networkStr, portRange, threadsForProfile)
		if profilePortRange != "" && c.ui.PortRangeEntry != nil && profilePortRange != strings.TrimSpace(c.ui.PortRangeEntry.Text) {
			c.ui.PortRangeEntry.SetText(profilePortRange)
		}
		if c.ui.ThreadsEntry != nil && profileThreads > 0 && profileThreads != threadsForProfile {
			c.ui.ThreadsEntry.SetText(strconv.Itoa(profileThreads))
		}
		if strings.TrimSpace(profileNote) != "" {
			c.ui.StatusLabel.SetText(profileNote)
			autoProfileNote = profileNote
		}
	}
	logger.LogDebug("[StartScan] Вызов ApplyScanRunStart")
	c.actions.ApplyScanRunStart(autoProfileNote)
	logger.LogDebug("[StartScan] Вычисление таймаута")
	scanUITimeout := estimateScanUITimeout(networkStr, strings.TrimSpace(c.ui.PortRangeEntry.Text), strings.TrimSpace(c.ui.TimeoutEntry.Text), strings.TrimSpace(c.ui.ThreadsEntry.Text), c.ui.ScanTCPPortsCheck.Checked, c.ui.ScanUDPCheck.Checked)
	logger.LogDebug("GUI таймаут сканирования: %v", scanUITimeout)
	logger.LogDebug("[StartScan] Создание workerCfg")
	timeoutSec := 2
	if v, err := strconv.Atoi(strings.TrimSpace(c.ui.TimeoutEntry.Text)); err == nil && v > 0 {
		timeoutSec = v
	}
	portRange := strings.TrimSpace(c.ui.PortRangeEntry.Text)
	if portRange == "" {
		portRange = "1-65535"
	}
	threads := 50
	if v, err := strconv.Atoi(strings.TrimSpace(c.ui.ThreadsEntry.Text)); err == nil && v > 0 {
		threads = v
	}
	workerCfg := scand.Config{
		NetworkCIDR:    networkStr,
		Timeout:        time.Duration(timeoutSec) * time.Second,
		PortRange:      portRange,
		Threads:        threads,
		ShowClosed:     false,
		ScanTCPPorts:   c.ui.ScanTCPPortsCheck.Checked,
		ScanUDP:        c.ui.ScanUDPCheck.Checked,
		GrabBanners:    c.ui.ScanBannersCheck != nil && c.ui.ScanBannersCheck.Checked,
		OSDetectActive: c.ui.ScanOSActiveCheck != nil && c.ui.ScanOSActiveCheck.Checked,
		VerbosePortLog: c.ui.ScanVerboseLogsCheck != nil && c.ui.ScanVerboseLogsCheck.Checked,
	}
	logger.LogDebug("[StartScan] Создание runner")
	runner := scand.NewRunner()
	c.runner = runner
	logger.LogDebug("[StartScan] Запуск runner.Start")
	if err := runner.Start(workerCfg); err != nil {
		c.ui.StatusLabel.SetText("Не удалось запустить сканирование: " + err.Error())
		c.setResultsState(resultsStateStopped)
		c.ui.StageLabel.Hide()
		c.ui.ProgressBar.Hide()
		c.ui.ScanButton.Enable()
		c.ui.StopButton.Disable()
		if c.ui.CancelScanBtn != nil {
			c.ui.CancelScanBtn.Disable()
		}
		c.runner = nil
		c.actions.RenderScanResultsView()
		c.ui.StatusLabel.Refresh()
		c.ui.StageLabel.Refresh()
		c.ui.ProgressBar.Refresh()
		c.ui.ResultsStateLabel.Refresh()
		return
	}
	// GUI запускает daemon.Runner напрямую и НЕ публикует событие scan.started,
	// поэтому подписки event_bus (блокировка Старт / включение Стоп / показ
	// прогресса) не срабатывают. Выставляем состояние явно, иначе кнопка
	// «Запустить» остаётся активной, а «Стоп» — заблокированной.
	if c.ui.ScanButton != nil {
		c.ui.ScanButton.Disable()
	}
	if c.ui.StopButton != nil {
		c.ui.StopButton.Enable()
	}
	if c.ui.CancelScanBtn != nil {
		c.ui.CancelScanBtn.Enable()
	}
	if c.ui.StageLabel != nil {
		c.ui.StageLabel.Show()
		c.ui.StageLabel.SetText("Запуск сканирования…")
	}
	if c.ui.ProgressBar != nil {
		c.ui.ProgressBar.Show()
		c.ui.ProgressBar.SetValue(0)
	}
	c.actions.ObserveScanRunner(runner, scanStartTime, scanUITimeout)

	// Кнопки: сканирование запущено → Start неактивна, Stop активна.
	if c.ui.ScanButton != nil {
		c.ui.ScanButton.Disable()
	}
	if c.ui.StopButton != nil {
		c.ui.StopButton.Enable()
	}
}

// StopScan останавливает сканирование
func (c *ScanController) StopScan() {
	if c.runner == nil {
		return
	}
	// ВАЖНО: не скрываем MainToolbar — в нём кнопка «Полный экран», без
	// которой пользователь не мог вернуться в оконный режим.
	logger.Log("Пользователь инициировал остановку сканирования из GUI")
	if c.runner != nil {
		c.runner.Stop()
	}
	c.ui.StatusLabel.SetText("Сканирование остановлено пользователем")
	c.setResultsState(resultsStateStopped)
	c.ui.StageLabel.Hide()
	c.ui.ProgressBar.Hide()
	c.ui.ScanButton.Enable()
	c.ui.StopButton.Disable()
	if c.ui.CancelScanBtn != nil {
		c.ui.CancelScanBtn.Disable()
	}
	if c.ui.CopyDiagnosticsBtn != nil {
		c.ui.CopyDiagnosticsBtn.Disable()
	}
	if c.ui.SaveDiagnosticsBtn != nil {
		c.ui.SaveDiagnosticsBtn.Disable()
	}
	c.runner = nil
	c.actions.RenderScanResultsView()
	c.ui.StatusLabel.Refresh()
	c.ui.StageLabel.Refresh()
	c.ui.ProgressBar.Refresh()
	c.ui.ResultsStateLabel.Refresh()
}

// CopyScanDiagnostics копирует диагностику сканирования в буфер обмена.
func (c *ScanController) CopyScanDiagnostics(diagnosticsText string) {
	if c.ui.Window == nil {
		return
	}
	if diagnosticsText == "" || strings.Contains(strings.ToLower(diagnosticsText), "n/a") || strings.Contains(strings.ToLower(diagnosticsText), "выполняется") {
		dialog.ShowInformation("Информация", "Диагностика сканирования пока недоступна", c.ui.Window)
		return
	}
	fyne.CurrentApp().Clipboard().SetContent(diagnosticsText)
	dialog.ShowInformation("Готово", "Диагностика сканирования скопирована в буфер обмена", c.ui.Window)
}

// SaveScanDiagnostics сохраняет диагностику сканирования в файл.
func (c *ScanController) SaveScanDiagnostics(diagnosticsText string) {
	if c.ui.Window == nil {
		return
	}
	if diagnosticsText == "" || strings.Contains(strings.ToLower(diagnosticsText), "n/a") || strings.Contains(strings.ToLower(diagnosticsText), "выполняется") {
		dialog.ShowInformation("Информация", "Диагностика сканирования пока недоступна", c.ui.Window)
		return
	}

	defaultFileName := fmt.Sprintf("scan-diagnostics-%s.txt", time.Now().Format("2006-01-02-150405"))
	saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, c.ui.Window)
			return
		}
		if writer == nil {
			return
		}
		targetPath := writer.URI().Path()
		normalizedPath := targetPath
		if strings.ToLower(filepath.Ext(normalizedPath)) != ".txt" {
			normalizedPath += ".txt"
		}

		if normalizedPath == targetPath {
			defer writer.Close()
			if _, writeErr := writer.Write([]byte(diagnosticsText)); writeErr != nil {
				dialog.ShowError(fmt.Errorf("ошибка при сохранении диагностики: %v", writeErr), c.ui.Window)
				return
			}
		} else {
			_ = writer.Close()
			if writeErr := os.WriteFile(normalizedPath, []byte(diagnosticsText), 0600); writeErr != nil {
				dialog.ShowError(fmt.Errorf("ошибка при сохранении диагностики: %v", writeErr), c.ui.Window)
				return
			}
		}

		dialog.ShowInformation("Готово", fmt.Sprintf("Диагностика сканирования сохранена: %s", normalizedPath), c.ui.Window)
	}, c.ui.Window)
	saveDialog.SetFileName(defaultFileName)
	saveDialog.Show()
}
