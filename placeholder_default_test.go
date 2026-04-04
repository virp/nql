package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultPlaceholderFormatIsQuestion(t *testing.T) {
	resetDefaultPlaceholderFormat(t)

	sql, args, err := Select("id").From("users").Where("id = ?", 1).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestSetDefaultPlaceholderFormatAffectsNewBuilders(t *testing.T) {
	resetDefaultPlaceholderFormat(t)
	SetDefaultPlaceholderFormat(Dollar)

	sql, args, err := Select("id").From("users").Where("id = ?", 1).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE id = $1", sql)
	assert.Equal(t, []any{1}, args)
}

func TestSetDefaultPlaceholderFormatDoesNotChangeExistingBuilders(t *testing.T) {
	resetDefaultPlaceholderFormat(t)

	b := Select("id").From("users").Where("id = ?", 1)
	SetDefaultPlaceholderFormat(Dollar)

	sql, args, err := b.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestExplicitPlaceholderFormatOverridesGlobalDefault(t *testing.T) {
	resetDefaultPlaceholderFormat(t)
	SetDefaultPlaceholderFormat(Dollar)

	sql, args, err := Select("id").
		From("users").
		Where("id = ?", 1).
		PlaceholderFormat(Question).
		ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestSetDefaultPlaceholderFormatNilResetsToQuestion(t *testing.T) {
	resetDefaultPlaceholderFormat(t)
	SetDefaultPlaceholderFormat(Dollar)
	SetDefaultPlaceholderFormat(nil)

	sql, args, err := Select("id").From("users").Where("id = ?", 1).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestInsertSelectUsesOuterPlaceholderRewriteWithGlobalDefault(t *testing.T) {
	resetDefaultPlaceholderFormat(t)
	SetDefaultPlaceholderFormat(Dollar)

	sql, args, err := Insert("dst").
		Columns("field1").
		Prefix("WITH seed AS (SELECT ?)", 99).
		Select(
			Select("field1").
				From("src").
				Where("field2 = ?", 10),
		).
		ToSql()
	require.NoError(t, err)
	assert.Equal(t, "WITH seed AS (SELECT $1) INSERT INTO dst (field1) SELECT field1 FROM src WHERE field2 = $2", sql)
	assert.Equal(t, []any{99, 10}, args)
}

func resetDefaultPlaceholderFormat(t *testing.T) {
	t.Helper()

	previous := DefaultPlaceholderFormat()
	SetDefaultPlaceholderFormat(Question)
	t.Cleanup(func() {
		SetDefaultPlaceholderFormat(previous)
	})
}
