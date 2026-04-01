package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteBuilderToSql(t *testing.T) {
	sql, args, err := Delete("").
		Prefix("WITH prefix AS ?", 0).
		From("a").
		Where("b = ?", 1).
		OrderBy("c").
		Limit(2).
		Offset(3).
		Suffix("RETURNING ?", 4).
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "WITH prefix AS ? DELETE FROM a WHERE b = ? ORDER BY c LIMIT 2 OFFSET 3 RETURNING ?", sql)
	assert.Equal(t, []any{0, 1, 4}, args)
}

func TestDeleteBuilderToSqlErr(t *testing.T) {
	_, _, err := Delete("").ToSql()
	assert.EqualError(t, err, "delete statements must specify a From table")
}

func TestDeleteBuilderMustSql(t *testing.T) {
	assert.Panics(t, func() {
		Delete("").MustSql()
	})
}

func TestDeleteBuilderPlaceholders(t *testing.T) {
	b := Delete("test").Where("x = ? AND y = ?", 1, 2)

	sql, _, err := b.PlaceholderFormat(Question).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM test WHERE x = ? AND y = ?", sql)

	sql, _, err = b.PlaceholderFormat(Dollar).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM test WHERE x = $1 AND y = $2", sql)
}
