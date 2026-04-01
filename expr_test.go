package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConcatExpr(t *testing.T) {
	sql, args, err := ConcatExpr("COALESCE(name,", Expr("CONCAT(?,' ',?)", "f", "l"), ")").ToSql()
	require.NoError(t, err)
	assert.Equal(t, "COALESCE(name,CONCAT(?,' ',?))", sql)
	assert.Equal(t, []any{"f", "l"}, args)
}

func TestConcatExprBadType(t *testing.T) {
	_, _, err := ConcatExpr("prefix", 123, "suffix").ToSql()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "123 is not")
}

func TestExprEscapedQuestionMarks(t *testing.T) {
	sql, args, err := Expr("count(??)", Expr("x")).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "count(??)", sql)
	assert.Equal(t, []any{Expr("x")}, args)
}

func TestExprNestedSqlizer(t *testing.T) {
	sql, args, err := Expr("count(?)", Expr("nullif(a,?)", "b")).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "count(nullif(a,?))", sql)
	assert.Equal(t, []any{"b"}, args)
}

func TestExprNestedConjunction(t *testing.T) {
	sql, args, err := Expr("JOIN t1 ON ?", And{
		Eq{"id": 1},
		Expr("NOT c1"),
		Expr("? @@ ?", "x", "y"),
	}).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "JOIN t1 ON (id = ? AND NOT c1 AND ? @@ ?)", sql)
	assert.Equal(t, []any{1, "x", "y"}, args)
}

func TestEqToSql(t *testing.T) {
	sql, args, err := Eq{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestEqEmptyToSql(t *testing.T) {
	sql, args, err := Eq{}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, sqlTrue, sql)
	assert.Nil(t, args)
}

func TestEqNilToSql(t *testing.T) {
	sql, args, err := Eq{"name": nil}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name IS NULL", sql)
	assert.Empty(t, args)
}

func TestEqRejectsListValues(t *testing.T) {
	_, _, err := Eq{"id": []int{1, 2, 3}}.ToSql()
	assert.EqualError(t, err, `Eq does not accept list values; use In for key "id"`)
}

func TestNotEqToSql(t *testing.T) {
	sql, args, err := NotEq{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id <> ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestNotEqNilToSql(t *testing.T) {
	sql, args, err := NotEq{"name": nil}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name IS NOT NULL", sql)
	assert.Empty(t, args)
}

func TestNotEqRejectsListValues(t *testing.T) {
	_, _, err := NotEq{"id": []int{1, 2, 3}}.ToSql()
	assert.EqualError(t, err, `NotEq does not accept list values; use NotIn for key "id"`)
}

func TestEqUsesSortedKeys(t *testing.T) {
	sql, args, err := Eq{"b": 2, "a": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "a = ? AND b = ?", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestInToSql(t *testing.T) {
	sql, args, err := In{"id": []any{1, 2, 3}}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id IN (?,?,?)", sql)
	assert.Equal(t, []any{1, 2, 3}, args)
}

func TestNotInToSql(t *testing.T) {
	sql, args, err := NotIn{"id": []any{1, 2, 3}}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id NOT IN (?,?,?)", sql)
	assert.Equal(t, []any{1, 2, 3}, args)
}

func TestInEmptyToSql(t *testing.T) {
	sql, args, err := In{"id": []any{}}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, sqlFalse, sql)
	assert.Nil(t, args)
}

func TestNotInEmptyToSql(t *testing.T) {
	sql, args, err := NotIn{"id": []any{}}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, sqlTrue, sql)
	assert.Nil(t, args)
}

func TestInUsesSortedKeys(t *testing.T) {
	sql, args, err := In{
		"b": []any{3},
		"a": []any{1, 2},
	}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "a IN (?,?) AND b IN (?)", sql)
	assert.Equal(t, []any{1, 2, 3}, args)
}

func TestLikeToSql(t *testing.T) {
	sql, args, err := Like{"name": "%irrel"}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name LIKE ?", sql)
	assert.Equal(t, []any{"%irrel"}, args)
}

func TestNotLikeToSql(t *testing.T) {
	sql, args, err := NotLike{"name": "%irrel"}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name NOT LIKE ?", sql)
	assert.Equal(t, []any{"%irrel"}, args)
}

func TestILikeToSql(t *testing.T) {
	sql, args, err := ILike{"name": "sq%"}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name ILIKE ?", sql)
	assert.Equal(t, []any{"sq%"}, args)
}

func TestNotILikeToSql(t *testing.T) {
	sql, args, err := NotILike{"name": "sq%"}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "name NOT ILIKE ?", sql)
	assert.Equal(t, []any{"sq%"}, args)
}

func TestLikeRejectsNil(t *testing.T) {
	_, _, err := Like{"name": nil}.ToSql()
	assert.EqualError(t, err, "cannot use null with like operators")
}

func TestLikeRejectsListValues(t *testing.T) {
	_, _, err := Like{"name": []any{"a", "b"}}.ToSql()
	assert.EqualError(t, err, "cannot use list values with like operators")
}

func TestLtToSql(t *testing.T) {
	sql, args, err := Lt{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id < ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestLtOrEqToSql(t *testing.T) {
	sql, args, err := LtOrEq{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id <= ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestGtToSql(t *testing.T) {
	sql, args, err := Gt{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id > ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestGtOrEqToSql(t *testing.T) {
	sql, args, err := GtOrEq{"id": 1}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "id >= ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestComparisonRejectsNil(t *testing.T) {
	_, _, err := Lt{"id": nil}.ToSql()
	assert.EqualError(t, err, "cannot use null with less than or greater than operators")
}

func TestComparisonRejectsListValues(t *testing.T) {
	_, _, err := Gt{"id": []any{1, 2}}.ToSql()
	assert.EqualError(t, err, "cannot use list values with less than or greater than operators")
}

func TestComparisonUsesSortedKeys(t *testing.T) {
	sql, args, err := Lt{
		"b": 2,
		"a": 1,
	}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "a < ? AND b < ?", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestAndToSql(t *testing.T) {
	sql, args, err := And{
		Expr("a = ?", 1),
		Expr("b = ?", 2),
	}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "(a = ? AND b = ?)", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestOrToSql(t *testing.T) {
	sql, args, err := Or{
		Expr("a = ?", 1),
		Expr("b = ?", 2),
	}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "(a = ? OR b = ?)", sql)
	assert.Equal(t, []any{1, 2}, args)
}

func TestAndEmptyToSql(t *testing.T) {
	sql, args, err := And{}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, sqlTrue, sql)
	assert.Equal(t, []any{}, args)
}

func TestOrEmptyToSql(t *testing.T) {
	sql, args, err := Or{}.ToSql()
	require.NoError(t, err)
	assert.Equal(t, sqlFalse, sql)
	assert.Equal(t, []any{}, args)
}

func TestSelectBuilderWhereWithInAndOr(t *testing.T) {
	sql, args, err := Select("id").
		From("users").
		Where(Or{
			In{"status": []any{"active", "pending"}},
			Eq{"admin": true},
		}).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE (status IN (?,?) OR admin = ?)", sql)
	assert.Equal(t, []any{"active", "pending", true}, args)
}

func TestSelectBuilderWhereWithComparisonFamily(t *testing.T) {
	sql, args, err := Select("id").
		From("users").
		Where(And{
			GtOrEq{"age": 18},
			Lt{"age": 65},
		}).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE (age >= ? AND age < ?)", sql)
	assert.Equal(t, []any{18, 65}, args)
}
