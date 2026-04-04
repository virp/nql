package nql

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
)

// PlaceholderFormat rewrites question-mark placeholders into a target format.
type PlaceholderFormat interface {
	ReplacePlaceholders(sql string) (string, error)
}

var (
	// Question leaves placeholders unchanged.
	Question PlaceholderFormat = questionFormat{}

	// Dollar replaces ? with $1, $2, ...
	Dollar PlaceholderFormat = dollarFormat{}

	// Colon replaces ? with :1, :2, ...
	Colon PlaceholderFormat = colonFormat{}

	// AtP replaces ? with @p1, @p2, ...
	AtP PlaceholderFormat = atpFormat{}
)

var (
	defaultPlaceholderFormat   = Question
	defaultPlaceholderFormatMu sync.RWMutex
)

// SetDefaultPlaceholderFormat configures the placeholder format used by new builders.
// Passing nil resets the default to Question.
func SetDefaultPlaceholderFormat(f PlaceholderFormat) {
	defaultPlaceholderFormatMu.Lock()
	defer defaultPlaceholderFormatMu.Unlock()
	defaultPlaceholderFormat = normalizePlaceholderFormat(f)
}

// DefaultPlaceholderFormat returns the placeholder format used by new builders.
func DefaultPlaceholderFormat() PlaceholderFormat {
	defaultPlaceholderFormatMu.RLock()
	defer defaultPlaceholderFormatMu.RUnlock()
	return defaultPlaceholderFormat
}

func normalizePlaceholderFormat(f PlaceholderFormat) PlaceholderFormat {
	if f == nil {
		return Question
	}
	return f
}

type questionFormat struct{}

func (questionFormat) ReplacePlaceholders(sql string) (string, error) {
	return sql, nil
}

type dollarFormat struct{}

func (dollarFormat) ReplacePlaceholders(sql string) (string, error) {
	return replacePositionalPlaceholders(sql, "$")
}

type colonFormat struct{}

func (colonFormat) ReplacePlaceholders(sql string) (string, error) {
	return replacePositionalPlaceholders(sql, ":")
}

type atpFormat struct{}

func (atpFormat) ReplacePlaceholders(sql string) (string, error) {
	return replacePositionalPlaceholders(sql, "@p")
}

// Placeholders returns comma-joined ? placeholders.
func Placeholders(count int) string {
	if count < 1 {
		return ""
	}

	return strings.Repeat(",?", count)[1:]
}

func replacePositionalPlaceholders(sql, prefix string) (string, error) {
	buf := &bytes.Buffer{}
	i := 0
	for {
		p := strings.Index(sql, "?")
		if p == -1 {
			break
		}

		if len(sql[p:]) > 1 && sql[p:p+2] == "??" {
			buf.WriteString(sql[:p])
			buf.WriteString("?")
			if len(sql[p:]) == 1 {
				break
			}
			sql = sql[p+2:]
			continue
		}

		i++
		buf.WriteString(sql[:p])
		_, _ = fmt.Fprintf(buf, "%s%d", prefix, i)
		sql = sql[p+1:]
	}

	buf.WriteString(sql)
	return buf.String(), nil
}
