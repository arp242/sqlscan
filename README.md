sqlscan is a Go package to tokenize SQL queries.

Fork of https://github.com/muir/sqltoken, but has no external dependencies,
fixes a few bugs, and removes MySQL DELIMITER support (which complicates and
slows parsing quite a lot for what seems like a fairly questionable feature).

Usage
-----
Reference: https://pkg.go.dev/zgo.at/sqlscan

Import as `zgo.at/sqlscan`; the main function is sqlscan.Tokenize(), which
returns an iterator:

    // Prints:
    // Word            | select
    // Whitespace      |
    // Literal         | 'hello'
    for t := range sqlscan.Tokenize(`select 'hello'`, sqlscan.ConfigPostgreSQL) {
        fmt.Printf("%-15s | %s\n", t.Type, t.Text)
    }

The second parameter is to select the SQL dialect; there are a few pre-defined
sqlscan.Config\* options available, or you can construct your own by using
sqlscan.With\*.

There is also sqlscan.Collect(), which returns sqlscan.Tokens with a String()
method that prints the tokens as SQL:

    // Prints:
    // select 'hello'
    fmt.Println(sqlscan.Collect(sqlscan.Tokenize(`select 'hello'`, sqlscan.ConfigPostgreSQL))
