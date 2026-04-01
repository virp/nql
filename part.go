package nql

import (
	"fmt"
	"io"
)

type part struct {
	pred any
	args []any
}

func newPart(pred any, args ...any) Sqlizer {
	return &part{pred: pred, args: args}
}

func (p part) ToSql() (sql string, args []any, err error) {
	switch pred := p.pred.(type) {
	case nil:
		return "", nil, nil
	case Sqlizer:
		return nestedToSql(pred)
	case string:
		return pred, p.args, nil
	default:
		return "", nil, fmt.Errorf("expected string or Sqlizer, not %T", pred)
	}
}

func nestedToSql(s Sqlizer) (string, []any, error) {
	if raw, ok := s.(rawSqlizer); ok {
		return raw.toSqlRaw()
	}

	return s.ToSql()
}

func appendToSql(parts []Sqlizer, w io.Writer, sep string, args []any) ([]any, error) {
	wrotePart := false
	for _, p := range parts {
		partSQL, partArgs, err := nestedToSql(p)
		if err != nil {
			return nil, err
		}
		if partSQL == "" {
			continue
		}

		if wrotePart {
			if _, err := io.WriteString(w, sep); err != nil {
				return nil, err
			}
		}

		if _, err := io.WriteString(w, partSQL); err != nil {
			return nil, err
		}
		args = append(args, partArgs...)
		wrotePart = true
	}

	return args, nil
}
