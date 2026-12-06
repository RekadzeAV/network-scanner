package gui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// onboarding.go — онбординг первого запуска (RD-ONB-01).
//
// Fyne v2.7.1 не имеет тултипов/aria (см. GUI_DESIGN_RECOMMENDATIONS H-04),
// поэтому роль контекстной подсказки играет одноразовый баннер «Быстрый старт»,
// который пользователь может закрыть («Понятно»); факт закрытия сохраняется в
// настройках (prefOnboardingDismissed) и баннер больше не показывается.

// onboardingDismissedValue — парсинг значения настройки «онбординг закрыт».
// Вынесен как pure-функция для unit-теста (без App/Preferences).
func onboardingDismissedValue(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), "true")
}

// onboardingDismissed сообщает, закрыт ли баннер онбординга.
func (a *App) onboardingDismissed() bool {
	if a == nil || a.myApp == nil {
		return false
	}
	return onboardingDismissedValue(a.myApp.Preferences().String(prefOnboardingDismissed))
}

// dismissOnboarding сохраняет факт закрытия баннера.
func (a *App) dismissOnboarding() {
	if a == nil || a.myApp == nil {
		return
	}
	a.myApp.Preferences().SetString(prefOnboardingDismissed, "true")
}

// buildOnboardingBanner строит одноразовый баннер «Быстрый старт».
// Возвращает nil, если баннер уже закрыт (чтобы не занимать место в layout).
func (a *App) buildOnboardingBanner() fyne.CanvasObject {
	if a.onboardingDismissed() {
		return nil
	}
	hint := widget.NewLabel("Быстрый старт: укажите сеть (CIDR) или оставьте пустым для автоопределения, затем нажмите «Запустить сканирование». Результаты появятся ниже по мере ответа сети.")
	hint.Wrapping = fyne.TextWrapWord
	gotIt := widget.NewButtonWithIcon("Понятно", iconConfirm(), func() {
		a.dismissOnboarding()
		if a.onboardingCard != nil {
			a.onboardingCard.Hide()
		}
	})
	gotIt.Importance = widget.LowImportance
	a.onboardingCard = widget.NewCard("Быстрый старт", "", container.NewVBox(hint, gotIt))
	return a.onboardingCard
}