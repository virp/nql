package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInsertBuilderToSql(t *testing.T) {
	sql, args, err := Insert("").
		Prefix("WITH prefix AS ?", 0).
		Into("a").
		Options("DELAYED", "IGNORE").
		Columns("b", "c").
		Values(1, 2).
		Values(3, Expr("? + 1", 4)).
		Suffix("RETURNING ?", 5).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "WITH prefix AS ? INSERT DELAYED IGNORE INTO a (b,c) VALUES (?,?),(?,? + 1) RETURNING ?", sql)
	assert.Equal(t, []any{0, 1, 2, 3, 4, 5}, args)
}

func TestInsertBuilderToSqlErr(t *testing.T) {
	_, _, err := Insert("").Values(1).ToSql()
	require.EqualError(t, err, "insert statements must specify a table")

	_, _, err = Insert("x").ToSql()
	assert.EqualError(t, err, "insert statements must have at least one set of values or select clause")
}

func TestInsertBuilderMustSql(t *testing.T) {
	assert.Panics(t, func() {
		Insert("").MustSql()
	})
}

func TestInsertBuilderPlaceholders(t *testing.T) {
	b := Insert("test").Values(1, 2)

	sql, _, err := b.PlaceholderFormat(Question).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO test VALUES (?,?)", sql)

	sql, _, err = b.PlaceholderFormat(Dollar).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO test VALUES ($1,$2)", sql)
}

func TestInsertBuilderSetMap(t *testing.T) {
	sql, args, err := Insert("table").SetMap(map[string]any{
		"field3": 3,
		"field1": 1,
		"field2": 2,
	}).ToSql()

	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO table (field1,field2,field3) VALUES (?,?,?)", sql)
	assert.Equal(t, []any{1, 2, 3}, args)
}

func TestInsertBuilderSelect(t *testing.T) {
	sql, args, err := Insert("table2").
		Columns("field1").
		Select(Select("field1").From("table1").Where(Eq{"field1": 1})).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO table2 (field1) SELECT field1 FROM table1 WHERE field1 = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestInsertBuilderReplace(t *testing.T) {
	sql, _, err := Replace("table").Values(1).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "REPLACE INTO table VALUES (?)", sql)
}

func TestInsertBuilderSelectWithDollarPlaceholders(t *testing.T) {
	sql, args, err := Insert("dst").
		Columns("field1").
		Select(
			Select("field1").
				From("src").
				Where("field2 = ?", 10).
				PlaceholderFormat(Dollar),
		).
		PlaceholderFormat(Dollar).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO dst (field1) SELECT field1 FROM src WHERE field2 = $1", sql)
	assert.Equal(t, []any{10}, args)
}
