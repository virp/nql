// Package nql provides lightweight, composable builders for SQL queries and
// expressions.
//
// The package builds SQL text together with bound args, but does not execute
// queries. Its core abstraction is Sqlizer, which renders SQL and args through
// ToSql and allows builders and expressions to be nested.
//
// nql includes mutable builders for SELECT, INSERT, UPDATE, and DELETE
// statements. Builders can be branched with Clone when callers need to derive a
// variation without mutating the original builder.
//
// The package also includes helper expressions for predicates, aliases, CASE
// expressions, nested Sqlizer composition, and placeholder rewriting.
package nql
