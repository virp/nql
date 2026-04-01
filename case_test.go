package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCaseToSqlWithValue(t *testing.T) {
	sql, args, err := Case("number").
		When("1", "one").
		When("2", "two").
		Else(Expr("?", "big number")).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "CASE number WHEN 1 THEN one WHEN 2 THEN two ELSE ? END", sql)
	assert.Equal(t, []any{"big number"}, args)
}

func TestCaseToSqlWithExprValue(t *testing.T) {
	sql, args, err := Case("? > ?", 10, 5).
		When("true", "'T'").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "CASE ? > ? WHEN true THEN 'T' END", sql)
	assert.Equal(t, []any{10, 5}, args)
}

func TestCaseToSqlWithoutValue(t *testing.T) {
	sql, args, err := Case().
		When(Expr("x > ?", 1), Expr("CONCAT('x is greater than ', ?)", 2)).
		Else("42").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "CASE WHEN x > ? THEN CONCAT('x is greater than ', ?) ELSE 42 END", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestCaseToSqlRequiresWhen(t *testing.T) {
	_, _, err := Case("something").Else("42").ToSql()
	assert.EqualError(t, err, "case expression must contain at lease one WHEN clause")
}

func TestCaseMustSqlPanics(t *testing.T) {
	assert.Panics(t, func() {
		Case("").MustSql()
	})
}
