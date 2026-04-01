package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectBuilderToSql(t *testing.T) {
	subQ := Select("aa", "bb").From("dd")

	sql, args, err := Select("a", "b").
		Prefix("WITH prefix AS ?", 0).
		Distinct().
		Columns("c").
		Column("a > ?", 100).
		Column(Alias(subQ, "subq")).
		From("e").
		JoinClause("CROSS JOIN j1").
		Join("j2").
		LeftJoin("j3").
		RightJoin("j4").
		InnerJoin("j5").
		CrossJoin("j6").
		Where("f = ?", 4).
		Where(Eq{"g": 5}).
		GroupBy("l").
		Having("m = n").
		OrderByClause("? DESC", 1).
		OrderBy("o ASC", "p DESC").
		Limit(12).
		Offset(13).
		Suffix("FETCH FIRST ? ROWS ONLY", 14).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t,
		"WITH prefix AS ? SELECT DISTINCT a, b, c, a > ?, (SELECT aa, bb FROM dd) AS subq FROM e CROSS JOIN j1 JOIN j2 LEFT JOIN j3 RIGHT JOIN j4 INNER JOIN j5 CROSS JOIN j6 WHERE f = ? AND g = ? GROUP BY l HAVING m = n ORDER BY ? DESC, o ASC, p DESC LIMIT 12 OFFSET 13 FETCH FIRST ? ROWS ONLY",
		sql,
	)
	assert.Equal(t, []any{0, 100, 4, 5, 1, 14}, args)
}

func TestSelectBuilderFromSelect(t *testing.T) {
	sql, args, err := Select("a", "b").
		FromSelect(Select("c").From("d").Where(Eq{"i": 0}), "subq").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "SELECT a, b FROM (SELECT c FROM d WHERE i = ?) AS subq", sql)
	assert.Equal(t, []any{0}, args)
}

func TestSelectBuilderPlaceholders(t *testing.T) {
	b := Select("test").Where("x = ? AND y = ?")

	sql, _, err := b.PlaceholderFormat(Question).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT test WHERE x = ? AND y = ?", sql)

	sql, _, err = b.PlaceholderFormat(Dollar).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT test WHERE x = $1 AND y = $2", sql)

	sql, _, err = b.PlaceholderFormat(Colon).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT test WHERE x = :1 AND y = :2", sql)

	sql, _, err = b.PlaceholderFormat(AtP).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT test WHERE x = @p1 AND y = @p2", sql)
}

func TestSelectBuilderWithCaseColumn(t *testing.T) {
	sql, args, err := Select().
		Column(Alias(
			Case("number").When("1", "one").Else(Expr("?", "many")),
			"name_case",
		)).
		From("items").
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "SELECT (CASE number WHEN 1 THEN one ELSE ? END) AS name_case FROM items", sql)
	assert.Equal(t, []any{"many"}, args)
}

func TestSelectBuilderToSqlErr(t *testing.T) {
	_, _, err := Select().From("x").ToSql()
	assert.EqualError(t, err, "select statements must have at least one result column")
}

func TestSelectBuilderMustSqlPanics(t *testing.T) {
	assert.Panics(t, func() {
		Select().From("foo").MustSql()
	})
}
