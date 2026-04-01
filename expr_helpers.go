package nql

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	sqlTrue  = "(1=1)"
	sqlFalse = "(1=0)"
)

type predicateRenderer func(key string, val any) (string, []any, error)

func sortedKeys(exp map[string]any) []string {
	keys := make([]string, 0, len(exp))
	for key := range exp {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func renderMapPredicates(exp map[string]any, emptySQL string, render predicateRenderer) (sql string, args []any, err error) {
	if len(exp) == 0 {
		return emptySQL, nil, nil
	}

	keys := sortedKeys(exp)
	exprs := make([]string, 0, len(keys))
	args = make([]any, 0, len(keys))
	for _, key := range keys {
		var expr string
		var exprArgs []any
		expr, exprArgs, err = render(key, exp[key])
		if err != nil {
			return "", nil, err
		}
		exprs = append(exprs, expr)
		args = append(args, exprArgs...)
	}

	return strings.Join(exprs, " AND "), args, nil
}

func renderInPredicates(exp map[string][]any, op, emptyExpr string) (string, []any, error) {
	if len(exp) == 0 {
		return sqlTrue, nil, nil
	}

	keys := make([]string, 0, len(exp))
	for key := range exp {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	exprs := make([]string, 0, len(keys))
	var args []any
	for _, key := range keys {
		values := exp[key]
		if len(values) == 0 {
			exprs = append(exprs, emptyExpr)
			continue
		}

		exprs = append(exprs, fmt.Sprintf("%s %s (%s)", key, op, Placeholders(len(values))))
		args = append(args, values...)
	}

	return strings.Join(exprs, " AND "), args, nil
}

func joinConjunction(items []Sqlizer, sep, emptySQL string) (string, []any, error) {
	if len(items) == 0 {
		return emptySQL, []any{}, nil
	}

	sqlParts := make([]string, 0, len(items))
	var args []any
	for _, item := range items {
		partSQL, partArgs, err := nestedToSql(item)
		if err != nil {
			return "", nil, err
		}
		if partSQL == "" {
			continue
		}
		sqlParts = append(sqlParts, partSQL)
		args = append(args, partArgs...)
	}

	if len(sqlParts) == 0 {
		return "", args, nil
	}

	return fmt.Sprintf("(%s)", strings.Join(sqlParts, sep)), args, nil
}

func renderLikePredicates(exp map[string]any, op string) (sql string, args []any, err error) {
	return renderMapPredicates(exp, "", func(key string, val any) (string, []any, error) {
		switch typed := val.(type) {
		case nil:
			return "", nil, errors.New("cannot use null with like operators")
		case []any, []string, []int, []int64, []float64, []bool:
			return "", nil, errors.New("cannot use list values with like operators")
		default:
			_ = typed
			return fmt.Sprintf("%s %s ?", key, op), []any{val}, nil
		}
	})
}

func renderComparisonPredicates(exp map[string]any, op string) (sql string, args []any, err error) {
	return renderMapPredicates(exp, "", func(key string, val any) (string, []any, error) {
		switch typed := val.(type) {
		case nil:
			return "", nil, errors.New("cannot use null with less than or greater than operators")
		case []any, []string, []int, []int64, []float64, []bool:
			return "", nil, errors.New("cannot use list values with less than or greater than operators")
		default:
			_ = typed
			return fmt.Sprintf("%s %s ?", key, op), []any{val}, nil
		}
	})
}
