package nql

import (
	"fmt"
)

type wherePart part

func newWherePart(pred any, args ...any) Sqlizer {
	return &wherePart{pred: pred, args: args}
}

func (p wherePart) ToSql() (sql string, args []any, err error) {
	switch pred := p.pred.(type) {
	case nil:
		return "", nil, nil
	case rawSqlizer:
		return pred.toSqlRaw()
	case Sqlizer:
		return pred.ToSql()
	case map[string]any:
		return Eq(pred).ToSql()
	case string:
		return pred, p.args, nil
	default:
		return "", nil, fmt.Errorf("expected string-keyed map, string or Sqlizer, not %T", pred)
	}
}
