package nql

import "testing"

var (
	benchmarkSQL  string
	benchmarkArgs []any
	benchmarkErr  error
)

func BenchmarkSelectSimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Select("id").
			From("users").
			Where(Eq{"active": true}).
			ToSql()
	}
}

func BenchmarkSelectComplex(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Select("u.id", "u.name").
			Prefix("WITH recent AS (SELECT ?)", 1).
			Distinct().
			Column(Alias(
				Select("count(*)").
					From("orders o").
					Where("o.user_id = u.id"),
				"order_count",
			)).
			From("users u").
			LeftJoin("profiles p ON p.user_id = u.id").
			Where(And{
				Eq{"u.active": true},
				Expr("p.country = ?", "RU"),
			}).
			GroupBy("u.id", "u.name").
			Having("count(*) > ?", 1).
			OrderBy("u.id DESC").
			Limit(20).
			Offset(40).
			Suffix("FETCH FIRST ? ROWS ONLY", 20).
			ToSql()
	}
}

func BenchmarkInsertMultiRow(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Insert("users").
			Columns("id", "name", "active").
			Values(1, "alice", true).
			Values(2, "bob", false).
			Values(3, "carol", true).
			ToSql()
	}
}

func BenchmarkUpdateWithCase(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Update("users").
			Set("status", Case().
				When(Expr("last_login_at >= ?", 1700000000), Expr("?", "active")).
				Else(Expr("?", "stale")),
			).
			Set("updated_at", 1800000000).
			Where(Eq{"tenant_id": 42}).
			Where("deleted_at IS NULL").
			ToSql()
	}
}

func BenchmarkDeleteSimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Delete("sessions").
			Where("expires_at < ?", 1700000000).
			Limit(100).
			ToSql()
	}
}

func BenchmarkPlaceholderRewriteDollar(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		benchmarkSQL, benchmarkArgs, benchmarkErr = Select("id", "email").
			From("users").
			Where("active = ?", true).
			Where("tenant_id = ?", 42).
			OrderBy("id DESC").
			Limit(50).
			PlaceholderFormat(Dollar).
			ToSql()
	}
}
