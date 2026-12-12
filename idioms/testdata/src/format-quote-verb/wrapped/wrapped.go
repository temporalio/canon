package wrapped

import "format-quote-verb/sqlbuf"

func imported(b *sqlbuf.Buffer, name string) {
	b.Myprintf("'%s'", name)
	b.Myprintf("name = '%s'", name)
	b.Where("WHERE ", "x = '%s'", name)
	sqlbuf.Logf("'%s'", name)                                                      // want `use %q instead of quoting %s or %v by hand`
	_ = sqlbuf.Lastf("'%s'", name)                                                 // want `use %q instead of quoting %s or %v by hand`
	b.Myprintf("not found: '%s'", name)                                            // want `use %q instead of quoting %s or %v by hand`
	_ = sqlbuf.Preconditionf("no poller with build ID '%s', use force=true", name) // want `use %q instead of quoting %s or %v by hand`
	_ = sqlbuf.Preconditionf("build_id='%s'", name)
	b.Myprintf("x=1 AND name <> \"%v\"", name)
}
