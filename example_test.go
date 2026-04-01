package nql

import "fmt"

func ExampleSelect() {
	sql, args, err := Select("id", "name").
		From("users").
		Where("active = ?", true).
		OrderBy("id DESC").
		Limit(5).
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// SELECT id, name FROM users WHERE active = ? ORDER BY id DESC LIMIT 5
	// [true]
}

func ExampleInsert() {
	sql, args, err := Insert("users").
		Columns("id", "name").
		Values(1, "alice").
		Values(2, "bob").
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// INSERT INTO users (id,name) VALUES (?,?),(?,?)
	// [1 alice 2 bob]
}

func ExampleUpdate() {
	sql, args, err := Update("users").
		SetMap(map[string]any{
			"name":       "alice",
			"updated_at": 1700000000,
		}).
		Where("id = ?", 7).
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// UPDATE users SET name = ?, updated_at = ? WHERE id = ?
	// [alice 1700000000 7]
}

func ExampleDelete() {
	sql, args, err := Delete("sessions").
		Where("expires_at < ?", 100).
		Limit(10).
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// DELETE FROM sessions WHERE expires_at < ? LIMIT 10
	// [100]
}

func ExampleCase() {
	sql, args, err := Select("id").
		Column(Alias(
			Case().
				When(Expr("score >= ?", 90), Expr("?", "A")).
				Else(Expr("?", "B")),
			"grade",
		)).
		From("results").
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// SELECT id, (CASE WHEN score >= ? THEN ? ELSE ? END) AS grade FROM results
	// [90 A B]
}

func ExampleExpr_nested() {
	sql, args, err := Expr("COALESCE(?, ?)", Expr("nickname"), "unknown").ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// COALESCE(nickname, ?)
	// [unknown]
}

func ExampleSelectBuilder_PlaceholderFormat() {
	sql, args, err := Select("id").
		From("users").
		Where("email = ?", "a@example.com").
		PlaceholderFormat(Dollar).
		ToSql()
	if err != nil {
		panic(err)
	}

	fmt.Println(sql)
	fmt.Println(args)
	// Output:
	// SELECT id FROM users WHERE email = $1
	// [a@example.com]
}
