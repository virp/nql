package nql

import (
	"bytes"
	"fmt"
	"strings"
)

type expr struct {
	sql  string
	args []any
}

// Expr builds an expression from a SQL fragment and arguments.
func Expr(sql string, args ...any) Sqlizer {
	return expr{sql: sql, args: args}
}

func (e expr) ToSql() (sql string, args []any, err error) {
	simple := true
	for _, arg := range e.args {
		if _, ok := arg.(Sqlizer); ok {
			simple = false
			break
		}
	}
	if simple {
		return e.sql, e.args, nil
	}

	buf := &bytes.Buffer{}
	ap := e.args
	sp := e.sql

	for err == nil && len(ap) > 0 && sp != "" {
		i := strings.Index(sp, "?")
		if i < 0 {
			break
		}
		if len(sp) > i+1 && sp[i+1:i+2] == "?" {
			buf.WriteString(sp[:i+2])
			sp = sp[i+2:]
			continue
		}

		if as, ok := ap[0].(Sqlizer); ok {
			var isql string
			var iargs []any
			isql, iargs, err = as.ToSql()
			buf.WriteString(sp[:i])
			buf.WriteString(isql)
			args = append(args, iargs...)
		} else {
			buf.WriteString(sp[:i+1])
			args = append(args, ap[0])
		}

		ap = ap[1:]
		sp = sp[i+1:]
	}

	buf.WriteString(sp)
	return buf.String(), append(args, ap...), err
}

type concatExpr []any

// ConcatExpr builds an expression by concatenating strings and Sqlizers.
func ConcatExpr(parts ...any) Sqlizer {
	return concatExpr(parts)
}

func (ce concatExpr) ToSql() (sql string, args []any, err error) {
	for _, part := range ce {
		switch p := part.(type) {
		case string:
			sql += p
		case Sqlizer:
			partSQL, partArgs, err := p.ToSql()
			if err != nil {
				return "", nil, err
			}
			sql += partSQL
			args = append(args, partArgs...)
		default:
			return "", nil, fmt.Errorf("%#v is not a string or Sqlizer", part)
		}
	}
	return sql, args, nil
}

type aliasExpr struct {
	expr  Sqlizer
	alias string
}

// Alias wraps a Sqlizer with an SQL alias.
func Alias(expr Sqlizer, alias string) Sqlizer {
	return aliasExpr{expr: expr, alias: alias}
}

func (e aliasExpr) ToSql() (string, []any, error) {
	sql, args, err := e.expr.ToSql()
	if err != nil {
		return "", nil, err
	}

	return fmt.Sprintf("(%s) AS %s", sql, e.alias), args, nil
}

// Eq is syntactic sugar for use with Where/Having methods.
type Eq map[string]any

func (eq Eq) ToSql() (string, []any, error) {
	return renderMapPredicates(map[string]any(eq), sqlTrue, func(key string, val any) (string, []any, error) {
		switch typed := val.(type) {
		case nil:
			return key + " IS NULL", nil, nil
		case []any:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		case []string:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		case []int:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		case []int64:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		case []float64:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		case []bool:
			return "", nil, fmt.Errorf("Eq does not accept list values; use In for key %q", key)
		default:
			_ = typed
			return key + " = ?", []any{val}, nil
		}
	})
}

// NotEq is syntactic sugar for use with Where/Having methods.
type NotEq map[string]any

func (neq NotEq) ToSql() (string, []any, error) {
	return renderMapPredicates(map[string]any(neq), sqlTrue, func(key string, val any) (string, []any, error) {
		switch typed := val.(type) {
		case nil:
			return key + " IS NOT NULL", nil, nil
		case []any:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		case []string:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		case []int:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		case []int64:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		case []float64:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		case []bool:
			return "", nil, fmt.Errorf("NotEq does not accept list values; use NotIn for key %q", key)
		default:
			_ = typed
			return key + " <> ?", []any{val}, nil
		}
	})
}

// In is explicit syntactic sugar for IN conditions.
type In map[string][]any

func (in In) ToSql() (string, []any, error) {
	return renderInPredicates(map[string][]any(in), "IN", sqlFalse)
}

// NotIn is explicit syntactic sugar for NOT IN conditions.
type NotIn map[string][]any

func (notIn NotIn) ToSql() (string, []any, error) {
	return renderInPredicates(map[string][]any(notIn), "NOT IN", sqlTrue)
}

// Like is explicit syntactic sugar for LIKE conditions.
type Like map[string]any

func (lk Like) ToSql() (string, []any, error) {
	return renderLikePredicates(map[string]any(lk), "LIKE")
}

// NotLike is explicit syntactic sugar for NOT LIKE conditions.
type NotLike map[string]any

func (nlk NotLike) ToSql() (string, []any, error) {
	return renderLikePredicates(map[string]any(nlk), "NOT LIKE")
}

// ILike is explicit syntactic sugar for ILIKE conditions.
type ILike map[string]any

func (ilk ILike) ToSql() (string, []any, error) {
	return renderLikePredicates(map[string]any(ilk), "ILIKE")
}

// NotILike is explicit syntactic sugar for NOT ILIKE conditions.
type NotILike map[string]any

func (nilk NotILike) ToSql() (string, []any, error) {
	return renderLikePredicates(map[string]any(nilk), "NOT ILIKE")
}

// Lt is explicit syntactic sugar for less-than conditions.
type Lt map[string]any

func (lt Lt) ToSql() (string, []any, error) {
	return renderComparisonPredicates(map[string]any(lt), "<")
}

// LtOrEq is explicit syntactic sugar for less-than-or-equal conditions.
type LtOrEq map[string]any

func (ltOrEq LtOrEq) ToSql() (string, []any, error) {
	return renderComparisonPredicates(map[string]any(ltOrEq), "<=")
}

// Gt is explicit syntactic sugar for greater-than conditions.
type Gt map[string]any

func (gt Gt) ToSql() (string, []any, error) {
	return renderComparisonPredicates(map[string]any(gt), ">")
}

// GtOrEq is explicit syntactic sugar for greater-than-or-equal conditions.
type GtOrEq map[string]any

func (gtOrEq GtOrEq) ToSql() (string, []any, error) {
	return renderComparisonPredicates(map[string]any(gtOrEq), ">=")
}

type conj []Sqlizer

func (c conj) join(sep, emptySQL string) (string, []any, error) {
	return joinConjunction([]Sqlizer(c), sep, emptySQL)
}

// And is an AND conjunction of Sqlizers.
type And []Sqlizer

func (a And) ToSql() (string, []any, error) {
	return conj(a).join(" AND ", sqlTrue)
}

// Or is an OR conjunction of Sqlizers.
type Or []Sqlizer

func (o Or) ToSql() (string, []any, error) {
	return conj(o).join(" OR ", sqlFalse)
}
