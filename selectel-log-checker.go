package selectel_linter

import (
	"go/ast"
	"go/token"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

func (f *Plugin) run(pass *analysis.Pass) (any, error) {
	if pass.TypesInfo == nil {
		return nil, nil
	}

	// Собираем все ключевые слова: встроенные + кастомные из настроек (локально, без глобального состояния)
	var keywords []string
	if !f.settings.DisableDefaultSensitiveData {
		keywords = append(keywords, sensitiveKeywords...)
	}
	keywords = append(keywords, f.settings.CustomSensitiveDataPatterns...)

	// Компилируем регулярки для всех ключевых слов
	regexps := make([]*regexp.Regexp, len(keywords))
	for i, kw := range keywords {
		regexps[i] = regexp.MustCompile(`(?i)\b` + kw + `\b`)
	}

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		if !checkPkgAndMethod(call, pass, logMethods) {
			return
		}

		f.analyzeArgs(call.Args, pass, keywords, regexps)
	})

	return nil, nil
}

var sensitiveKeywords = []string{"password", "passwd", "secret", "token", "api_key", "apikey", "auth", "credential"}

var logMethods = map[string]struct{}{
	"Debug": {}, "Info": {}, "Warn": {}, "Error": {},
	"Panic": {}, "Fatal": {}, "DPanic": {},

	"Debugf": {}, "Infof": {}, "Warnf": {}, "Errorf": {},
	"Panicf": {}, "Fatalf": {}, "DPanicf": {},

	"Debugw": {}, "Infow": {}, "Warnw": {}, "Errorw": {},
	"Panicw": {}, "Fatalw": {}, "DPanicw": {},

	"DebugContext": {}, "InfoContext": {}, "WarnContext": {}, "ErrorContext": {},
	"Log": {}, "LogAttrs": {},
}

var zapStructs = map[string]struct{}{
	"String": {}, "Int": {}, "Int64": {}, "Float64": {}, "Bool": {},
	"Any": {}, "Object": {}, "ObjectRef": {}, "Namespace": {},
}

func checkPkgAndMethod(call *ast.CallExpr, pass *analysis.Pass, checkMap map[string]struct{}) bool {
	selExpr, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	obj := pass.TypesInfo.Uses[selExpr.Sel]
	if obj == nil || obj.Pkg() == nil {
		return false
	}

	pkgPath := obj.Pkg().Path()
	if pkgPath != "go.uber.org/zap" && pkgPath != "log/slog" {
		return false
	}

	if _, ok := checkMap[selExpr.Sel.Name]; !ok {
		return false
	}

	return true
}

func (f *Plugin) analyzeArgs(args []ast.Expr, pass *analysis.Pass, keywords []string, regexps []*regexp.Regexp) {
	for _, arg := range args {
		switch a := arg.(type) {
		// Если аргумент — строковый литерал, проверяем его на 1-3 правила
		case *ast.BasicLit:
			if a.Kind != token.STRING {
				continue
			}

			val, err := strconv.Unquote(a.Value)
			if err != nil {
				continue
			}

			// Правила 1, 2 и 3 применяются вместе, чтобы избежать конфликтующих фиксов на одну позицию
			checkLiteral(a, val, pass, !f.settings.DisableUpperCase, !f.settings.DisableNonEnglish)

		// Если аргумент — бинарное выражение (например, конкатенация строк), рекурсивно анализируем его части
		case *ast.BinaryExpr:
			f.analyzeArgs([]ast.Expr{a.X, a.Y}, pass, keywords, regexps)

		// Если аргумент — идентификатор (переменная), проверяем его имя на совпадение с чувствительными ключевыми словами (правило 4)
		case *ast.Ident:
			// Правило 4: имя переменной совпадает с чувствительным ключевым словом (password, token и т.д.)
			if !f.settings.DisableSensitiveData {
				checkSensitiveDataIdent(a, pass, keywords, regexps)
			}

		// Для других типов аргументов если это вызов функции структурирования логов (например, zap.String("key", "value")), проверяем её аргументы на 1-4 правила
		case *ast.CallExpr:
			if checkPkgAndMethod(a, pass, zapStructs) {
				f.analyzeArgs(a.Args, pass, keywords, regexps)
			}
		}
	}
}

// checkLiteral проверяет правила 1, 2 и 3 для строкового литерала.
// Все нарушения объединяются в один SuggestedFix, чтобы избежать
// конфликтующих правок на одну и ту же позицию в файле.
func checkLiteral(arg *ast.BasicLit, val string, pass *analysis.Pass, checkUpper, checkNonEng bool) {
	if len(val) == 0 {
		return
	}

	fixed := val
	var messages []string

	// Правило 1: первая буква строчная
	if checkUpper && 'A' <= fixed[0] && fixed[0] <= 'Z' {
		messages = append(messages, "log message should start with a lowercase letter")
		fixed = strings.ToLower(string(fixed[0])) + fixed[1:]
	}

	// Правила 2 и 3: только английские буквы, цифры и базовые пробельные символы
	if checkNonEng {
		var clean strings.Builder
		for _, r := range fixed {
			if 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || r == ' ' || '0' <= r && r <= '9' || r == '\n' || r == '\t' {
				clean.WriteRune(r)
			}
		}
		if clean.String() != fixed {
			messages = append(messages, "log message should contain only english letters and digits, without special characters or emojis")
			fixed = clean.String()
		}
	}

	if len(messages) == 0 {
		return
	}

	// Один SuggestedFix, применяющий все исправления сразу
	fix := analysis.SuggestedFix{
		Message: strings.Join(messages, "; "),
		TextEdits: []analysis.TextEdit{
			{
				Pos:     arg.Pos(),
				End:     arg.End(),
				NewText: []byte(strconv.Quote(fixed)),
			},
		},
	}

	// Отдельный Diagnostic для каждого сообщения, но фикс только в первом,
	// чтобы не дублировать одинаковые правки.
	for i, msg := range messages {
		d := analysis.Diagnostic{
			Pos:     arg.Pos(),
			End:     arg.End(),
			Message: msg,
		}
		if i == 0 {
			d.SuggestedFixes = []analysis.SuggestedFix{fix}
		}
		pass.Report(d)
	}
}

// checkSensitiveDataIdent проверяет правило 4 для переменных:
func checkSensitiveDataIdent(arg *ast.Ident, pass *analysis.Pass, keywords []string, regexps []*regexp.Regexp) {
	for i, re := range regexps {
		if re.MatchString(arg.Name) {
			pass.Report(analysis.Diagnostic{
				Pos:     arg.Pos(),
				End:     arg.End(),
				Message: "log message may contain sensitive data: " + keywords[i],
			})
			return
		}
	}
}
