package nql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectBuilderMutatesInPlace(t *testing.T) {
	b := Select("id")

	b.From("users")
	b.Where("active = ?", true)
	b.OrderBy("id ASC")

	sql, args, err := b.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE active = ? ORDER BY id ASC", sql)
	assert.Equal(t, []any{true}, args)
}

func TestSelectBuilderRemoveLimitAndOffset(t *testing.T) {
	sql, _, err := Select("*").
		From("users").
		Limit(10).
		Offset(20).
		RemoveLimit().
		RemoveOffset().
		ToSql()

	require.NoError(t, err)
	assert.Equal(t, "SELECT * FROM users", sql)
}

func TestInsertBuilderValuesAccumulateAcrossCalls(t *testing.T) {
	b := Insert("users").Columns("id", "name")

	b.Values(1, "alice")
	b.Values(2, "bob")

	sql, args, err := b.PlaceholderFormat(Dollar).ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO users (id,name) VALUES ($1,$2),($3,$4)", sql)
	assert.Equal(t, []any{1, "alice", 2, "bob"}, args)
}

func TestUpdateBuilderMutatesAcrossCalls(t *testing.T) {
	b := Update("users")

	b.Set("name", "alice")
	b.Where("id = ?", 7)

	sql, args, err := b.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE users SET name = ? WHERE id = ?", sql)
	assert.Equal(t, []any{"alice", 7}, args)
}

func TestDeleteBuilderMutatesAcrossCalls(t *testing.T) {
	b := Delete("sessions")

	b.Where("expires_at < ?", 100)
	b.Limit(5)

	sql, args, err := b.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM sessions WHERE expires_at < ? LIMIT 5", sql)
	assert.Equal(t, []any{100}, args)
}

func TestSelectBuilderCloneMutationDoesNotChangeOriginal(t *testing.T) {
	base := Select("id").From("users").Where("active = ?", true)
	clone := base.Clone().OrderBy("id DESC")

	baseSQL, baseArgs, err := base.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE active = ?", baseSQL)
	assert.Equal(t, []any{true}, baseArgs)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users WHERE active = ? ORDER BY id DESC", cloneSQL)
	assert.Equal(t, []any{true}, cloneArgs)
}

func TestSelectBuilderCloneIsolatedFromOriginalMutation(t *testing.T) {
	base := Select("id").From("users")
	clone := base.Clone()

	base.Where("active = ?", true)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "SELECT id FROM users", cloneSQL)
	assert.Empty(t, cloneArgs)
}

func TestInsertBuilderCloneMutationDoesNotChangeOriginal(t *testing.T) {
	base := Insert("users").Columns("id", "name").Values(1, "alice")
	clone := base.Clone().Values(2, "bob")

	baseSQL, baseArgs, err := base.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO users (id,name) VALUES (?,?)", baseSQL)
	assert.Equal(t, []any{1, "alice"}, baseArgs)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO users (id,name) VALUES (?,?),(?,?)", cloneSQL)
	assert.Equal(t, []any{1, "alice", 2, "bob"}, cloneArgs)
}

func TestInsertBuilderCloneIsolatedFromOriginalMutation(t *testing.T) {
	base := Insert("users").Columns("id", "name").Values(1, "alice")
	clone := base.Clone()

	base.Values(2, "bob")

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO users (id,name) VALUES (?,?)", cloneSQL)
	assert.Equal(t, []any{1, "alice"}, cloneArgs)
}

func TestInsertBuilderCloneOwnsInnerValueRows(t *testing.T) {
	base := Insert("users").Columns("id", "name").Values(1, "alice")
	clone := base.Clone()

	base.data.Values[0][1] = "eve"

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO users (id,name) VALUES (?,?)", cloneSQL)
	assert.Equal(t, []any{1, "alice"}, cloneArgs)
}

func TestUpdateBuilderCloneMutationDoesNotChangeOriginal(t *testing.T) {
	base := Update("users").Set("name", "alice").Where("id = ?", 7)
	clone := base.Clone().Set("updated_at", 123)

	baseSQL, baseArgs, err := base.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE users SET name = ? WHERE id = ?", baseSQL)
	assert.Equal(t, []any{"alice", 7}, baseArgs)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE users SET name = ?, updated_at = ? WHERE id = ?", cloneSQL)
	assert.Equal(t, []any{"alice", 123, 7}, cloneArgs)
}

func TestUpdateBuilderCloneIsolatedFromOriginalMutation(t *testing.T) {
	base := Update("users").Set("name", "alice")
	clone := base.Clone()

	base.Where("id = ?", 7)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "UPDATE users SET name = ?", cloneSQL)
	assert.Equal(t, []any{"alice"}, cloneArgs)
}

func TestDeleteBuilderCloneMutationDoesNotChangeOriginal(t *testing.T) {
	base := Delete("sessions").Where("expires_at < ?", 100)
	clone := base.Clone().Limit(5)

	baseSQL, baseArgs, err := base.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM sessions WHERE expires_at < ?", baseSQL)
	assert.Equal(t, []any{100}, baseArgs)

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM sessions WHERE expires_at < ? LIMIT 5", cloneSQL)
	assert.Equal(t, []any{100}, cloneArgs)
}

func TestDeleteBuilderCloneIsolatedFromOriginalMutation(t *testing.T) {
	base := Delete("sessions").Where("expires_at < ?", 100)
	clone := base.Clone()

	base.OrderBy("expires_at ASC")

	cloneSQL, cloneArgs, err := clone.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM sessions WHERE expires_at < ?", cloneSQL)
	assert.Equal(t, []any{100}, cloneArgs)
}

func TestBuilderCloneNilReceiver(t *testing.T) {
	var selectBuilder *SelectBuilder
	var insertBuilder *InsertBuilder
	var updateBuilder *UpdateBuilder
	var deleteBuilder *DeleteBuilder

	assert.Nil(t, selectBuilder.Clone())
	assert.Nil(t, insertBuilder.Clone())
	assert.Nil(t, updateBuilder.Clone())
	assert.Nil(t, deleteBuilder.Clone())
}
