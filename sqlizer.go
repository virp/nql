package nql

// Sqlizer builds SQL text with bound args.
type Sqlizer interface {
	ToSql() (string, []any, error)
}

// rawSqlizer builds SQL without final placeholder replacement.
// It is used for nested builders.
type rawSqlizer interface {
	toSqlRaw() (string, []any, error)
}
