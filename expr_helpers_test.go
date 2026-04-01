package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortedKeys(t *testing.T) {
	keys := sortedKeys(map[string]any{
		"b": 2,
		"a": 1,
		"c": 3,
	})

	assert.Equal(t, []string{"a", "b", "c"}, keys)
}

func TestRenderMapPredicatesUsesSortedKeys(t *testing.T) {
	sql, args, err := renderMapPredicates(
		map[string]any{"b": 2, "a": 1},
		sqlTrue,
		func(key string, val any) (string, []any, error) {
			return key + " = ?", []any{val}, nil
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "a = ? AND b = ?", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestRenderMapPredicatesEmpty(t *testing.T) {
	sql, args, err := renderMapPredicates(map[string]any{}, sqlTrue, nil)
	require.NoError(t, err)
	assert.Equal(t, sqlTrue, sql)
	assert.Nil(t, args)
}

func TestRenderInPredicates(t *testing.T) {
	sql, args, err := renderInPredicates(
		map[string][]any{
			"b": {3},
			"a": {1, 2},
		},
		"IN",
		sqlFalse,
	)

	require.NoError(t, err)
	assert.Equal(t, "a IN (?,?) AND b IN (?)", sql)
	assert.Equal(t, []any{1, 2, 3}, args)
}

func TestRenderInPredicatesEmptyList(t *testing.T) {
	sql, args, err := renderInPredicates(
		map[string][]any{"a": {}},
		"IN",
		sqlFalse,
	)

	require.NoError(t, err)
	assert.Equal(t, sqlFalse, sql)
	assert.Nil(t, args)
}

func TestJoinConjunction(t *testing.T) {
	sql, args, err := joinConjunction(
		[]Sqlizer{
			Expr("a = ?", 1),
			Expr("b = ?", 2),
		},
		" AND ",
		sqlTrue,
	)

	require.NoError(t, err)
	assert.Equal(t, "(a = ? AND b = ?)", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestJoinConjunctionEmpty(t *testing.T) {
	sql, args, err := joinConjunction(nil, " AND ", sqlTrue)
	require.NoError(t, err)
	assert.Equal(t, sqlTrue, sql)
	assert.Equal(t, []any{}, args)
}
