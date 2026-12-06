package redact

import "regexp"

// pattern — шаблон маскирования с собственным replacement.
type pattern struct {
	re          *regexp.Regexp
	replacement string
}

// sensitivePatterns маскируют секреты в текстовом виде (ключ=значение,
// флаги CLI). Порядок важен: более специфичные шаблоны идут раньше.
var sensitivePatterns = []pattern{
	// key=value / key: value, где key — известное имя секрета.
	// Значение обрывается по пробе, запятой, точке с запятой или кавычке.
	{
		re:          regexp.MustCompile(`(?i)\b(password|passwd|pwd|token|secret|api[-_]?key|access[-_]?key|client[-_]?secret)\b(\s*[:=]\s*)([^\s,;"]+)`),
		replacement: `$1$2***`,
	},
	// Флаги командной строки: --password value / --token=value и т.п.
	{
		re:          regexp.MustCompile(`(?i)(--(?:password|passwd|token|secret|api[-_]?key|access[-_]?key|client[-_]?secret))(\s+|=)([^\s]+)`),
		replacement: `$1$2***`,
	},
	// Короткий флаг -p value (значение не начинается с дефиса, чтобы не
	// задеть соседние флаги и обычный текст).
	{
		re:          regexp.MustCompile(`(?i)(\s-p\s+)([^\s-][^\s]*)`),
		replacement: `$1***`,
	},
}

// jsonSecretPattern маскирует значения секретных полей в JSON-подобных
// структурах (включая вложенные), сохраняя кавычки.
var jsonSecretPattern = pattern{
	re: regexp.MustCompile(
		`(?i)("(?:password|passwd|pwd|token|secret|api[-_]?key|access[-_]?key|client[-_]?secret)"\s*:\s*")([^"]*)(")`,
	),
	replacement: `$1***$3`,
}

// SanitizeText masks common secret patterns in logs/output.
//
// Покрывает: key=value, флаги CLI, JSON-поля. Произвольные base64/hex-строки
// не маскируются (это даёт ложные срабатывания) — только значения с явными
// именами секретов.
func SanitizeText(s string) string {
	out := s
	// Сначала JSON (сохраняет кавычки), затем текстовые шаблоны.
	out = jsonSecretPattern.re.ReplaceAllString(out, jsonSecretPattern.replacement)
	for _, p := range sensitivePatterns {
		out = p.re.ReplaceAllString(out, p.replacement)
	}
	return out
}
