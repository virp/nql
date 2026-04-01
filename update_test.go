package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateBuilderToSql(t *testing.T) {
	sql, args, err := Update("").
		Prefix("WITH prefix AS ?", 0).
		Table("a").
		Set("b", Expr("? + 1", 1)).
		SetMap(map[string]any{"c": 2}).
		Set("c1", Case("status").When("1", "2").When("2", "1")).
		Set("c2", Case().When("a = 2", Expr("?", "foo")).When("a = 3", Expr("?", "bar"))).
		Set("c3", Select("a").From("b")).
		Where("d = ?", 3).
		OrderBy("e").
		Limit(4).
		Offset(5).
		Suffix("RETURNING ?", 6).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t,
		"WITH prefix AS ? UPDATE a SET b = ? + 1, c = ?, c1 = CASE status WHEN 1 THEN 2 WHEN 2 THEN 1 END, c2 = CASE WHEN a = 2 THEN ? WHEN a = 3 THEN ? END, c3 = (SELECT a FROM b) WHERE d = ? ORDER BY e LIMIT 4 OFFSET 5 RETURNING ?",
		sql,
	)
	assert.Equal(t, []any{0, 1, 2, "foo", "bar", 3, 6}, args)
}

func TestUpdateBuilderToSqlErr(t *testing.T) {
	_, _, err := Update("").Set("x", 1).ToSql()
	require.EqualError(t, err, "update statements must specify a table")

	_, _, err = Update("x").ToSql()
	assert.EqualError(t, err, "update statements must have at least one Set clause")
}

func TestUpdateBuilderMustSql(t *testing.T) {
	assert.Panics(t, func() {
		Update("").MustSql()
	})
}

func TestUpdateBuilderPlaceholders(t *testing.T) {
	b := Update("test").SetMap(map[string]any{"x": 1, "y": 2})

	sql, _, err := b.PlaceholderFormat(Question).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE test SET x = ?, y = ?", sql)

	sql, _, err = b.PlaceholderFormat(Dollar).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE test SET x = $1, y = $2", sql)
}

func TestUpdateBuilderFrom(t *testing.T) {
	sql, args, err := Update("employees").
		Set("sales_count", 100).
		From("accounts").
		Where("accounts.name = ?", "ACME").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "UPDATE employees SET sales_count = ? FROM accounts WHERE accounts.name = ?", sql)
	assert.Equal(t, []any{100, "ACME"}, args)
}

func TestUpdateBuilderFromSelect(t *testing.T) {
	sql, args, err := Update("employees").
		Set("sales_count", 100).
		FromSelect(
			Select("id").
				From("accounts").
				Where("accounts.name = ?", "ACME"),
			"subquery",
		).
		Where("employees.account_id = subquery.id").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "UPDATE employees SET sales_count = ? FROM (SELECT id FROM accounts WHERE accounts.name = ?) AS subquery WHERE employees.account_id = subquery.id", sql)
	assert.Equal(t, []any{100, "ACME"}, args)
}
