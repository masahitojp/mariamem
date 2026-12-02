from pathlib import Path
import sys

suite = Path(sys.argv[1])
fixture = suite / 'store' / 'fixture_test.go'
text = fixture.read_text()
for old, new in [
    ('if err := store.Migrate(ctx, db); err != nil {',
     '''if os.Getenv("MODELCASE_STATS_MODE") == "provisioned" {
        ddl, err := os.ReadFile(os.Getenv("STATS_DDL"))
        if err != nil { return err }
        if _, err := db.ExecContext(ctx, string(ddl)); err != nil { return err }
    }
    if err := store.Migrate(ctx, db); err != nil {'''),
    ('cfg.DialFunc = s.DialContext', '''cfg.DialFunc = s.DialContext
    if os.Getenv("MODELCASE_STATS_MODE") == "never" {
        if cfg.Params == nil { cfg.Params = make(map[string]string) }
        cfg.Params["use_stat_tables"] = "'NEVER'"
    }'''),
    ('storeRuntimeMetrics(initialMetrics)', '''storeRuntimeMetrics(initialMetrics)
    if err := store.ExportUpdateProbe(); err != nil { panic(err) }'''),
]:
    assert text.count(old)==1
    text=text.replace(old,new)
fixture.write_text(text)
seed = suite / 'store' / 'seed.go'
text = seed.read_text()
anchor = '\tdefer tx.Rollback()\n\tinsOrder'
assert text.count(anchor)==1
text=text.replace(anchor,'\tdefer tx.Rollback()\n\tdefer saveStockLoad()\n\tinsOrder')
anchor='reserve.ExecContext(ctx, it.Quantity, it.ProductID)'
assert text.count(anchor)==1
seed.write_text(text.replace(anchor,'probeStockExec(ctx, reserve, it.Quantity, it.ProductID)'))
template = Path(__file__).with_name('stats_timer.go.txt').read_text()
(suite/'store'/'update_probe.go').write_text(template)
