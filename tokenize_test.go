package sqltoken

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var tests = map[string][][]string{
	// These should work with any configuration.
	"common": [][]string{
		{"", ""},
		{"", "c01"},
		{"", "c02;morestuff"},
		{"", "c03--cmt;\nstuff2"},
		{"", "c04-an-dom"},
		{"", "c05_singles '' \t'a''b'; ';\\''"},
		{"", "c06_doubles \"\" \t\"\\\"\"; \";\\\"\""},
		{"", "c07_singles -'' \t-'a''b'; -';\\''"},
		{"", "c08_doubles -\"\" \t-\"\\\"\"; -\";\\\"\""},
		{"", `c09 r-an-dom ";;";';'-";" -';'-`},
		{"", "c10-//"},
		{"", "c11-//-/- "},
		{"", "c12/\";\"\r\n\";\" -/\";\" "},
		{"", "c13/';' ';' /*;*/-/';' "},
		{"", "c14-/*;*/ -//*\n\t;*/ "},
		{"", "c15 .5 "},
		{"", "c16 .5 0.5 30.5 40 40.13 40.15e8 40e8 .4e8 .4e20 "},
		{"", "c17 /* foo \n */"},
		{"", "c18 'unterminated "},
		{"", `c19 "unterminated `},
		{"", `c20 'unterminated \`},
		{"", `c21 "unterminated \"`},
		{"", "c22 .@"},
		{"", "c23 .@ "},
		{"", "c24 7ee"},
		{"", "c25 7eg"},
		{"", "c26 7ee "},
		{"", "c27 7eg "},
		{"", "c28 /* foo "},
		{"", "c29 7e8 "},
		{"", "c30 7e8"},
		{"", "c31 7.0e"},
		{"", "c32 7.0e "},
		{"", "c33 eèҾ ҾeèҾ"},
		{"", "c34 ⁖ +⁖ +⁖*"},
		{"", "c35 ๒"},
		{"", "c36 ๒ "},
		{"", "c37 ๒⎖๒ "},
		{"", "c38 ⎖๒ "},
		{"", "c39 -- comment w/o end"},
		{"", "c40 .๒ "},
		{"", "c40 abnormal\u2008space"},
		{"", "c41 abnormal \u2008space"},
		{"", "c42 abnormal\u2008 space"},
		{"", "c43 ."},
		{"", "c44 ๒๒ "},
		{"", "c45 3e๒๒๒ "},
		{"", "c46 3.7"},
		{"", "c47 3.7e19"},
		{"", "c48 3.7e2"},
		{"", "c49 😀"},
		{"", "c50 \x00"},
		{"", "c51 x\x00"},
		{"", "-- c52\n"},
		{"", "c53 z'not a prefixed literal'"},
		{"", "c54 z"},
	},

	"postgresql": [][]string{
		{"", "p01 #foo\n"},
		{"", "p02 ?\n"},
		{"", "p03 $17$8"},
		{"", "p04 U&'d\\0061t\\+000061' "},
		{"", "p05 0x1f x'1f' X'1f'"},
		{"", "p06 0b01 b'010' B'110'"},
		{"", "p07 $$footext$$ "},
		{"", "p08 $$foo!text$$"},
		{"", "p09 $q$foo$$text$q$ "},
		{"", "p10 $q$foo$$text$q$ "},
		{"", "p11 $$ "},
		{"", "p12 $$"},
		{"", "p13 $q$ "},
		{"", "p14 $ҾeèҾ$ $ DLa 32498 $ҾeèҾ$$"},
		{"", "p15 $ҾeèҾ$ $ DLa 32498 $ҾeèҾ$"},
		{"", "p16 $foo-$bar$foo-$ "},
		{"", "p16 n'mysql only'"},
		{"", "p16 _utf8'mysql only'"},
		{"", "p17 =@:?"},
		{"", "p18 n'martha''s family' "},
		{"", "p19 q'!martha''s family!' "},
		{"", "p20 nq'!martha''s family!' "},
		{"", "p21 3.7E9f "},
		{"", "p22 3.7D "},
		{"", "p23 3d "},
		{"", "p24 3.7E11F "},
		{"", "p25 @foo$ "},
		{"", "p26 f#o@o$ "},
		{"", "p27 #foo "},
		{"", "p28 foo$ "},
		{"", "p29 foo@ "},
		{"", "p30 foo# "},
		{"", "p31 _foo "},
		{"", "p32 E'martha''s family' "},
		{"", "p33 E'martha\\'s family' "},
		{"", "p34 E'back \\ slash' "},
	},

	"sqlite": [][]string{
		{"", "select ?, ?123, :one, @two, $456"},
	},

	"mysql": [][]string{
		{"", "m01 -# /# #;\n\tfoo"},
		{"", "m02 '#;', \"#;\", -# /# #;\n\tfoo"},
		{"", "m03 ??"},
		{"", "m04 $5"},
		{"", "m05 U&'d\\0061t\\+000061' "},
		{"", "m06 0x1f x'1f' X'1f'"},
		{"", "m07 0b01 b'010' B'110'"},
		{"", "m08 0b01"},
		{"", "m09 0x01"},
		{"", "m10 x'1f&"},
		{"", "m10 b'17"},
		{"", "m11 $$footext$$ "},
		{"", "m12 b'10"},
		{"", "m13 x'1f"},
		{"", "m14 n'national charset'"},
		{"", "m14 _utf8'redundent'"},
		{"", "m15 =@:$"},
		{"", "m16 n'martha''s family' "},
		{"", "m17 q'!martha''s family!' "},
		{"", "m18 nq'!martha''s family!' "},
		{"", "m19 @foo$ "},
		{"", "m20 f#o@o$ "},
		{"", "m21 #foo "},
		{"", "m22 foo$ "},
		{"", "m23 foo@ "},
		{"", "m24 foo# "},
		{"", "m25 _foo "},
		{"", "m26 :名前)"},
		{"", "m27 '' \t'\\''; ';\\''"},
		{"", "m28 -'' \t-'\\''; -';\\''"},
	},

	"mssql": [][]string{
		{"", "s01 @foo$ "},
		{"", "s02 f#o@o$ "},
		{"", "s03 #foo "},
		{"", "s04 foo$ "},
		{"", "s05 foo@ "},
		{"", "s06 foo# "},
		{"", "s07 _foo "},
		{"", "s08 'martha''s family' "},
		{"", "s09 n'martha''s family' "},
		{"", "s10 N'martha''s family' "},
		{"", "s11 @foo "},
		{"", "s12 @ "},
		{"", "s13 @8 "},
		{"", "s14 @88 "},
		{"", "s15 @foo$b "},
		{"", "s16 @foo$b"},
		{"", "s17 @88"},
		{"", "s18 @8"},
		{"", "s19 @"},
	},

	"oracle": [][]string{
		{"", "o1 'martha''s family' "},
		{"", "o2 n'martha''s family' "},
		{"", "o3 N'martha''s family' "},
		{"", "o4 q'!martha's family!' "},
		{"", "o5 q'<martha's >< family>' "},
		{"", "o6 Nq'(martha's )( family)' "},
		{"", "o7 Q'{martha's  family}' "},
		{"", "o8 nq'[martha's  family]' "},
		{"", "o9 nq' martha''s  family ' "},
		{"", "o10 Q' martha''s  family ' "},
		{"", "o11 3.7E9f "},
		{"", "o12 3.7D "},
		{"", "o13 3d "},
		{"", "o14 3.7E11F "},
		{"", "o15 :foo "},
		{"", "o16 : "},
		{"", "o17 :3 "},
		{"", "o17 @foo "},
		{"", "o16 :f "},
		{"", "o17 :f"},
		{"", "o18 ::foo "},
		{"", "o19 :::foo "},
		{"", "o20 ::::foo "},
	},

	"mssql-no-atword": [][]string{
		{"", "od1 @foo$ "},
		{"", "od2 @foo "},
		{"", "od3 @ "},
		{"", "od4 @8 "},
		{"", "od5 @88 "},
		{"", "od6 @88"},
		{"", "od7 @8"},
		{"", "od8 @"},
	},

	"mysql-named": [][]string{
		{"", "sqlx1 INSERT INTO foo (a,b,c,d) VALUES (:あ, :b, :キコ, :名前)"},
	},
}

func TestTokenize(t *testing.T) {
	var (
		noAtWord      = ConfigMSSQL &^ WithAtWord
		mysqlNamed    = ConfigMySQL | WithColonWord | WithColonWordUnicode
		postgresNamed = ConfigPostgreSQL | WithColonWord | WithColonWordUnicode
	)
	tests["postgres-named"] = tests["mysql-named"]

	cfgs := []struct {
		name string
		cfg  Config
	}{
		{"postgresql", ConfigPostgreSQL},
		{"sqlite", ConfigSQLite},
		{"mysql", ConfigMySQL},
		{"mssql", ConfigMSSQL},
		{"oracle", ConfigOracle},

		{"mssql-no-atword", noAtWord},
		{"mysql-named", mysqlNamed},
		{"postgres-named", postgresNamed},
	}

	for _, cfg := range cfgs {
		t.Run(cfg.name, func(t *testing.T) {
			for _, tt := range tests["common"] {
				t.Run("common-"+tt[0], func(t *testing.T) {
					have := Collect(Tokenize(tt[1], cfg.cfg)).String()
					if have != tt[1] {
						t.Fatalf("\nhave: %q\nwant: %q", have, tt[1])
					}
				})
			}
			for _, tt := range tests[cfg.name] {
				t.Run(cfg.name+"-"+tt[0], func(t *testing.T) {
					have := Collect(Tokenize(tt[1], cfg.cfg)).String()
					if have != tt[1] {
						t.Fatalf("\nhave: %q\nwant: %q", have, tt[1])
					}
				})
			}
		})
	}
}

func TestTokens(t *testing.T) {
	c := ConfigMySQL | WithColonWord | WithQuestionMark
	nows := ConfigPostgreSQL &^ (WithComment | WithWhitespace)

	tests := []struct {
		cfg     Config
		in      string
		want    Tokens
		wantstr string
	}{
		{c, `INSERT INTO foo (a,b,c,d) VALUES(NOW(), :b)`, Tokens{
			{Word, "INSERT"},
			{Whitespace, " "},
			{Word, "INTO"},
			{Whitespace, " "},
			{Word, "foo"},
			{Whitespace, " "},
			{Punctuation, "("},
			{Word, "a"},
			{Punctuation, ","},
			{Word, "b"},
			{Punctuation, ","},
			{Word, "c"},
			{Punctuation, ","},
			{Word, "d"},
			{Punctuation, ")"},
			{Whitespace, " "},
			{Word, "VALUES"},
			{Punctuation, "("},
			{Word, "NOW"},
			{Punctuation, "("},
			{Punctuation, ")"},
			{Punctuation, ","},
			{Whitespace, " "},
			{Parameter, ":b"},
			{Punctuation, ")"},
		}, ``},

		{c, "fourspace    tabspacetabnl\t \t\n? :param\x01", Tokens{
			{Word, "fourspace"},
			{Whitespace, "    "},
			{Word, "tabspacetabnl"},
			{Whitespace, "\t \t\n"},
			{Parameter, "?"},
			{Whitespace, " "},
			{Parameter, ":param"},
			{Whitespace, "\x01"}, // TODO: why as WS and not Other?
		}, ``},

		{c, `"quoted";;`, Tokens{
			{Literal, `"quoted"`},
			{Punctuation, `;`},
			{Punctuation, `;`},
		}, ``},

		{nows, "-- comment!\nhello /* */ world", Tokens{
			{Word, `hello`},
			{Word, `world`},
		}, `helloworld`},

		{ConfigSQLite, "select ?, ?123, :one, @two, $456 ", Tokens{
			{Type: Word, Text: "select"},
			{Type: Whitespace, Text: " "},
			{Type: Parameter, Text: "?"},
			{Type: Punctuation, Text: ","},
			{Type: Whitespace, Text: " "},
			{Type: Parameter, Text: "?123"},
			{Type: Punctuation, Text: ","},
			{Type: Whitespace, Text: " "},
			{Type: Parameter, Text: ":one"},
			{Type: Punctuation, Text: ","},
			{Type: Whitespace, Text: " "},
			{Type: Parameter, Text: "@two"},
			{Type: Punctuation, Text: ","},
			{Type: Whitespace, Text: " "},
			{Type: Parameter, Text: "$456"},
			{Type: Whitespace, Text: " "},
		}, ``},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			have := Collect(Tokenize(tt.in, tt.cfg))
			if !reflect.DeepEqual(have, tt.want) {
				t.Fatalf("\nhave:\n%s\nwant:\n%s", inspect(have), inspect(tt.want))
			}
			if tt.wantstr == "" {
				tt.wantstr = tt.in
			}
			if h := have.String(); h != tt.wantstr {
				t.Fatalf("Doesn't roundtrip\nhave: %q\nwant: %q", h, tt.wantstr)
			}
		})
	}
}

// Return with token type and text as:
//
//	[Word]      [WS]   [Word]          [WS]      [Param] [WS] [Param]  [WS]
//	"fourspace" "    " "tabspacetabnl" "\t \t\n" "?"     " "  ":param" "\x01"
func inspect(t Tokens) string {
	var (
		typs = new(strings.Builder)
		vals = new(strings.Builder)
	)
	for _, tt := range t {
		var (
			text = strconv.Quote(tt.Text)
			typ  = tt.Type.String()
		)
		switch tt.Type {
		case Whitespace:
			typ = "WS"
		case Punctuation:
			typ = "P"
		case Parameter:
			typ = "Param"
		}

		fmt.Fprintf(typs, "[%s] ", typ)
		fmt.Fprintf(vals, "%s ", text)

		lt, lv := len(typ)+2, utf8.RuneCountInString(text)
		if lt > lv {
			for range lt - lv {
				vals.WriteByte(' ')
			}
		} else {
			for range lv - lt {
				typs.WriteByte(' ')
			}
		}
	}
	typs.Grow(vals.Len() + 2)
	typs.WriteByte('\n')
	typs.WriteString(vals.String())
	typs.WriteByte('\n')
	return typs.String()
}

var bench = `
-- analyze
select pid, relname, phase, 'ANALYZE' as command, jsonb_build_object(
	'sample_blks_total',         sample_blks_total,
	'sample_blks_scanned',       sample_blks_scanned,
	'ext_stats_total',           ext_stats_total,
	'ext_stats_computed',        ext_stats_computed,
	'child_tables_total',        child_tables_total,
	'child_tables_done',         child_tables_done,
	'current_child_table_relid', current_child_table_relid
) as status
from pg_stat_progress_analyze
join pg_stat_all_tables using(relid)

-- basebackup
union select pid, 'n/a' as relname, phase, 'n/a' as command, jsonb_build_object(
	'backup_total',         backup_total,
	'backup_streamed',      backup_streamed,
	'tablespaces_total',    tablespaces_total,
	'tablespaces_streamed', tablespaces_streamed
) as status
from pg_stat_progress_basebackup

-- cluster
union select pid, relname, phase, 'CLUSTER' as command, jsonb_build_object(
	'heap_tuples_scanned', heap_tuples_scanned,
	'heap_tuples_written', heap_tuples_written,
	'heap_blks_total',     heap_blks_total,
	'heap_blks_scanned',   heap_blks_scanned,
	'index_rebuild_count', index_rebuild_count
) as status
from pg_stat_progress_cluster
join pg_stat_all_tables using(relid)

-- copy
union select pid, relname, 'n/a' as phase, command, jsonb_build_object(
	'type',             type,
	'bytes_processed',  bytes_processed,
	'bytes_total',      bytes_total,
	'tuples_processed', tuples_processed,
	'tuples_excluded',  tuples_excluded,
	'tuples_skipped',   tuples_skipped
) as status
from pg_stat_progress_copy
join pg_stat_all_tables using(relid)

-- create_index
union select pid, relname, phase, command, jsonb_build_object(
	'lockers_total',      lockers_total,
	'lockers_done',       lockers_done,
	'current_locker_pid', current_locker_pid,
	'blocks_total',       blocks_total,
	'blocks_done',        blocks_done,
	'tuples_total',       tuples_total,
	'tuples_done',        tuples_done,
	'partitions_total',   partitions_total,
	'partitions_done',    partitions_done
) as status
from pg_stat_progress_create_index
join pg_stat_all_tables using(relid)

-- vacuum
union select pid, relname, phase, 'VACUUM' as command, jsonb_build_object(
	'heap_blks_total',      heap_blks_total,
	'heap_blks_scanned',    heap_blks_scanned,
	'heap_blks_vacuumed',   heap_blks_vacuumed,
	'index_vacuum_count',   index_vacuum_count,
	'max_dead_tuple_bytes', max_dead_tuple_bytes,
	'dead_tuple_bytes',     dead_tuple_bytes,
	'num_dead_item_ids',    num_dead_item_ids,
	'indexes_total',        indexes_total,
	'indexes_processed',    indexes_processed
) as status
from pg_stat_progress_vacuum
join pg_stat_all_tables using(relid)
`

func BenchmarkTokenize(b *testing.B) {
	cfg := ConfigPostgreSQL //&^ (WithComment | WithWhitespace)
	b.Run("full", func(b *testing.B) {
		for b.Loop() {
			for t := range Tokenize(bench, cfg) {
				_ = t
			}
		}
	})
	b.Run("up to union", func(b *testing.B) {
		for b.Loop() {
			for t := range Tokenize(bench, cfg) {
				if t.Type == Word && t.Text == "union" {
					break
				}
			}
		}
	})
	b.Run("tag", func(b *testing.B) {
		for b.Loop() {
			for t := range Tokenize(bench, cfg) {
				if t.Type == Word {
					break
				}
			}
		}
	})
}

func BenchmarkCollect(b *testing.B) {
	cfg := ConfigPostgreSQL //&^ (WithComment | WithWhitespace)
	for b.Loop() {
		_ = Collect(Tokenize(bench, cfg))
	}
}
