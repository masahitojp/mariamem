"""Bounded real-host acceptance for the owned-template production contract."""
from concurrent.futures import ThreadPoolExecutor
import errno
import gc
import json
import os
from pathlib import Path
import resource
import shutil
import subprocess
import sys
import threading
import time

import mariamem
import pymysql
import pytest

HOST = os.environ.get("MARIAMEM_TEST_HOST")
pytestmark = pytest.mark.skipif(not HOST, reason="requires explicit real host")


def test_keep_database_preserves_connection_and_fork_state():
    with mariamem.start(host_binary=HOST) as parent:
        with pymysql.connect(**parent.connection_info(), autocommit=True) as conn, conn.cursor() as cursor:
            cursor.execute("CREATE TABLE kept(id INT PRIMARY KEY) ENGINE=InnoDB")
            cursor.execute("INSERT INTO kept VALUES (1)")
            cursor.execute("SET @marker = 'kept'")
            cursor.execute("SELECT CONNECTION_ID(), @marker")
            session = cursor.fetchone()

            with pytest.raises(ValueError, match="rollback cannot be combined"):
                parent.snapshot(keep_database=True, rollback=True)
            conn.begin()
            with pytest.raises(mariamem.TransactionActive) as caught:
                parent.snapshot(keep_database=True)
            assert not caught.value.closed
            conn.rollback()

            with parent.snapshot(keep_database=True, max_forks=2) as baseline:
                assert not parent.closed
                assert baseline.max_forks == 2
                cursor.execute("SELECT CONNECTION_ID(), @marker")
                assert cursor.fetchone() == session
                cursor.execute("INSERT INTO kept VALUES (2)")
                with baseline.fork() as child:
                    assert sql(child, "SELECT id FROM kept") == ((1,),)
                    sql(child, "INSERT INTO kept VALUES (3)")
                with baseline.fork() as sibling:
                    assert sql(sibling, "SELECT id FROM kept") == ((1,),)
            cursor.execute("SELECT id FROM kept ORDER BY id")
            assert cursor.fetchall() == ((1,), (2,))

        parent.wait_disconnected()
        with parent.snapshot() as baseline:
            assert parent.closed
            with baseline.fork() as child:
                assert sql(child, "SELECT id FROM kept ORDER BY id") == ((1,), (2,))


def test_bounded_remote_fork_and_recapture_release_source_slot(tmp_path):
    alternate = tmp_path / "other-host"
    shutil.copy2(HOST, alternate)
    with mariamem.start(host_binary=HOST) as root:
        sql(root, "CREATE TABLE cap_seed(id INT PRIMARY KEY)")
        sql(root, "INSERT INTO cap_seed VALUES(7)")
        root.wait_disconnected()
        with root.snapshot(max_forks=1) as baseline:
            remote = baseline.fork(host_binary=alternate, timeout=5)
            try:
                assert sql(remote, "SELECT * FROM cap_seed") == ((7,),)
                with pytest.raises(mariamem.HostError) as error:
                    baseline.fork(timeout=.04)
                assert error.value.code == "pool_timeout"
                assert "max_forks=1, occupied_slots=1" in str(error.value)
                assert sql(remote, "SELECT * FROM cap_seed") == ((7,),)
                with remote.snapshot(keep_database=True) as kept:
                    assert not remote._remote.done
                    with pytest.raises(mariamem.HostError) as error:
                        baseline.fork(timeout=.04)
                    assert error.value.code == "pool_timeout"
                    with kept.fork() as grandchild:
                        assert sql(grandchild, "SELECT * FROM cap_seed") == ((7,),)
                assert sql(remote, "SELECT * FROM cap_seed") == ((7,),)
                remote.wait_disconnected()
                with remote.snapshot(max_forks=1) as next_baseline:
                    assert remote._remote.done
                    with baseline.fork(timeout=5) as sibling:
                        assert sql(sibling, "SELECT * FROM cap_seed") == ((7,),)
                    baseline.close()
                    with next_baseline.fork(timeout=5) as grandchild:
                        assert sql(grandchild, "SELECT * FROM cap_seed") == ((7,),)
            finally:
                remote.close()


def test_bounded_parent_close_preserves_remote_child(tmp_path):
    alternate = tmp_path / "other-host"
    shutil.copy2(HOST, alternate)
    with mariamem.start(host_binary=HOST) as root:
        baseline = root.snapshot(max_forks=1)
        child = baseline.fork(host_binary=alternate, timeout=5)
        try:
            baseline.close()
            assert sql(child, "SELECT 42") == ((42,),)
        finally:
            baseline.close()
            child.close()
        assert child._remote.done
        assert not child._remote.source.root.exists()


@pytest.mark.parametrize('lost', ['source', 'target'])
def test_bounded_handoff_host_loss_preserves_independent_lineage(tmp_path, lost):
    alternate = tmp_path/'other-host'
    shutil.copy2(HOST, alternate)
    with mariamem.start(host_binary=HOST) as root:
        with root.snapshot(max_forks=1) as baseline:
            child = baseline.fork(host_binary=alternate, timeout=5)
            session = baseline._session if lost == 'source' else child._session
            session._process.kill()  # Fault injection of this entire owned host.
            assert session._exited.wait(3)
            try:
                if lost == 'source':
                    assert sql(child, 'SELECT 42') == ((42,),)
                    baseline.close()
                child.close()
                assert child._remote.done
                if lost == 'target':
                    with baseline.fork(timeout=5) as replacement:
                        assert sql(replacement, 'SELECT 42') == ((42,),)
            finally:
                child.close()


def test_bounded_invalid_control_values_preserve_source_and_sibling_sql():
    with mariamem.start(host_binary=HOST) as root:
        with root.snapshot(max_forks=2) as baseline:
            with baseline.fork(timeout=5) as source, baseline.fork(timeout=5) as sibling:
                for op, handle, fields in (
                    ('snapshot', source._handle, {'max_forks': 2**100}),
                    ('snapshot', source._handle, {'max_forks': True}),
                    ('fork', baseline._handle, {'fork_timeout': '2147483648s'}),
                    ('fork', baseline._handle, {'fork_timeout': 2**100}),
                ):
                    with pytest.raises(mariamem.HostError) as error:
                        baseline._session.request(op, handle=handle, response_timeout=2, **fields)
                    assert error.value.code == 'invalid_options' and not error.value.closed
                    assert sql(source, 'SELECT 17') == ((17,),)
                    assert sql(sibling, 'SELECT 19') == ((19,),)


def test_bounded_e2e_entry_resets_real_live_between_controlled_browser_cases():
    from types import SimpleNamespace
    from mariamem.e2e import BrowserEntry, Config
    events = []

    def prepare(source):
        sql(source, "CREATE TABLE entry_seed(id INT PRIMARY KEY)")
        sql(source, "INSERT INTO entry_seed VALUES(7)")

    def start(ctx, target, register):
        app = SimpleNamespace(identity='controlled-app', base_url='http://controlled.invalid',
                              connection_info=lambda: target,
                              quiesce_and_retire=lambda ctx: events.append('quiesce'),
                              stop_reap=lambda ctx: events.append('stop'))
        register(app)
        return app

    browser = SimpleNamespace(new_context=lambda: SimpleNamespace(
        new_page=lambda: object(), close=lambda: events.append('context.close')))
    with BrowserEntry(Config(prepare=prepare, start_ready=start, sole_work_source=True,
                            max_forks=2, options={'host_binary': HOST})) as entry:
        assert entry._baseline.max_forks == 2
        with entry.case(browser=browser) as first:
            assert sql(first.app, "SELECT * FROM entry_seed") == ((7,),)
            sql(first.app, "INSERT INTO entry_seed VALUES(8)")
        with entry.case(browser=browser) as second:
            assert sql(second.app, "SELECT * FROM entry_seed") == ((7,),)
        assert entry._live.status()['generation'] == 2
    assert events == ['quiesce', 'context.close', 'quiesce', 'context.close', 'stop']


def fd_count():
    if Path("/proc/self/fd").is_dir():
        return len(os.listdir("/proc/self/fd"))
    import fcntl
    count = 0
    for fd in range(resource.getrlimit(resource.RLIMIT_NOFILE)[0]):
        try:
            fcntl.fcntl(fd, fcntl.F_GETFD)
            count += 1
        except OSError as error:
            if error.errno != errno.EBADF:
                raise
    return count


def host_fd_count(pid):
    directory = Path(f"/proc/{pid}/fd")
    if directory.is_dir():
        return len(list(directory.iterdir()))
    # Numeric descriptor fields only: exclude cwd, executable and memory maps.
    text = subprocess.check_output(["/usr/sbin/lsof", "-a", "-p", str(pid), "-Ff"], text=True)
    return sum(line.startswith("f") and line[1:].isdigit() for line in text.splitlines())


def sql(db, statement, args=None):
    with pymysql.connect(**db.connection_info(), autocommit=True) as connection:
        with connection.cursor() as cursor:
            cursor.execute(statement, args)
            return cursor.fetchall()


def initial(db):
    assert sql(db, "SELECT id,label,OCTET_LENGTH(payload) FROM owned_items ORDER BY id") == (
        (1, "seed", 1024), (2, "seed", 1024), (3, "seed", 1024))
    assert sql(db, "SHOW COLUMNS FROM owned_items")[0][0] == "id"
    assert len(sql(db, "SHOW COLUMNS FROM owned_items")) == 3
    assert sql(db, "SHOW TABLES LIKE 'child_only'") == ()


def mutate(db, kind):
    initial(db)
    if kind == 0:
        # Exceeds initial table capacity: 8 MiB private growth.
        with pymysql.connect(**db.connection_info(), autocommit=True) as connection:
            with connection.cursor() as cursor:
                for first in range(100, 2148, 128):
                    cursor.executemany("INSERT INTO owned_items VALUES(%s,'child',%s)",
                                       [(i, b"x" * 4096) for i in range(first, first + 128)])
        assert sql(db, "SELECT COUNT(*) FROM owned_items") == ((2051,),)
    elif kind == 1:
        with pymysql.connect(**db.connection_info()) as connection:
            with connection.cursor() as cursor:
                cursor.execute("UPDATE owned_items SET label='rollback' WHERE id=1")
                cursor.execute("DELETE FROM owned_items WHERE id=2")
                connection.rollback()
                cursor.execute("SELECT COUNT(*) FROM owned_items")
                assert cursor.fetchone() == (3,)
                cursor.execute("UPDATE owned_items SET label='commit' WHERE id=1")
                cursor.execute("DELETE FROM owned_items WHERE id=2")
                connection.commit()
        assert sql(db, "SELECT id,label FROM owned_items ORDER BY id") == ((1, "commit"), (3, "seed"))
    else:
        sql(db, "ALTER TABLE owned_items ADD COLUMN child INT DEFAULT 7")
        sql(db, "CREATE TABLE child_only(id INT) ENGINE=InnoDB")
        sql(db, "DROP TABLE child_only")
        assert sql(db, "SELECT child FROM owned_items WHERE id=1") == ((7,),)


def prepared():
    with mariamem.start(host_binary=HOST) as source:
        sql(source, "CREATE TABLE owned_items(id INT PRIMARY KEY,label VARCHAR(32),payload LONGBLOB) ENGINE=InnoDB")
        sql(source, "INSERT INTO owned_items VALUES(1,'seed',REPEAT('a',1024)),(2,'seed',REPEAT('b',1024)),(3,'seed',REPEAT('c',1024))")
        source.wait_disconnected()
        return source.snapshot()


def test_duplicate_removal_mapping_snapshot_and_independent_forks():
    with mariamem.start(host_binary=HOST) as source:
        sql(source, "CREATE TABLE dedup_source(v TEXT)")
        sql(source, "INSERT INTO dedup_source VALUES('alice'),('bob'),('alice')")
        with pymysql.connect(**source.connection_info(), autocommit=True) as connection:
            with connection.cursor() as cursor:
                for _ in range(12):
                    cursor.execute("SELECT DISTINCT v FROM dedup_source")
                    assert tuple(sorted(cursor.fetchall())) == (("alice",), ("bob",))
        source.wait_disconnected()
        saved = source.snapshot()
    with saved:
        with saved.fork() as first, saved.fork() as second:
            sql(first, "INSERT INTO dedup_source VALUES('charlie')")
            assert tuple(sorted(sql(first, "SELECT DISTINCT v FROM dedup_source"))) == (
                ("alice",), ("bob",), ("charlie",))
            assert tuple(sorted(sql(second, "SELECT DISTINCT v FROM dedup_source"))) == (
                ("alice",), ("bob",))
        with saved.fork() as later:
            assert tuple(sorted(sql(later, "SELECT DISTINCT v FROM dedup_source"))) == (
                ("alice",), ("bob",))


def test_many_order_and_parallel_siblings():
    before_fd, before_threads = fd_count(), threading.active_count()
    with prepared() as saved:
        session = saved._session
        def work(kind):
            with saved.fork() as db:
                assert db.diagnostics["host_pid"] == session._process.pid
                mutate(db, kind)
        for kind in [0, 1, 2, 2, 0, 1, 1, 2, 0, *[i % 3 for i in range(10)]]:
            work(kind)
        with ThreadPoolExecutor(max_workers=4) as workers:
            list(workers.map(work, [i % 3 for i in range(16)]))
        with saved.fork() as child:
            saved.close()
            saved.close()
            initial(child)
        with pytest.raises(ValueError, match="closed"):
            saved.fork()
    gc.collect()
    assert fd_count() == before_fd
    assert threading.active_count() == before_threads
    assert session._process.poll() == 0
    assert not session.root.exists()


def test_modified_child_creates_new_baseline_without_changing_parent():
    before = fd_count()
    with prepared() as parent:
        with parent.fork() as child:
            mutate(child, 1)
            child.wait_disconnected()
            with child.snapshot() as derived:
                assert child.closed
                with derived.fork() as changed:
                    assert sql(changed, "SELECT id,label FROM owned_items ORDER BY id") == ((1, "commit"), (3, "seed"))
                with parent.fork() as unchanged:
                    initial(unchanged)
                parent.close()
                with derived.fork() as surviving:
                    assert sql(surviving, "SELECT id,label FROM owned_items ORDER BY id") == ((1, "commit"), (3, "seed"))
    assert fd_count() == before


def test_hundred_forks_and_ten_generations():
    before = fd_count()
    with prepared() as original:
        session = original._session
        host_fds = host_fd_count(session._process.pid)
        scratch = {p.relative_to(session.root) for p in session.root.rglob("*")}
        for _ in range(100):
            with original.fork() as child:
                initial(child)
        assert host_fd_count(session._process.pid) == host_fds
        assert {p.relative_to(session.root) for p in session.root.rglob("*")} == scratch
        parent = original
        derived = []
        try:
            for generation in range(10):
                with parent.fork() as child:
                    initial(child)
                    child.wait_disconnected()
                    parent = child.snapshot()
                    derived.append(parent)
            original.close()
            for old in derived[:-1]:
                old.close()
            with parent.fork() as last:
                initial(last)
        finally:
            for item in reversed(derived):
                item.close()
    assert fd_count() == before
    assert session._process.poll() == 0


def test_host_kill_loses_one_lineage_and_reaps_owned_directories():
    import signal
    with mariamem.start(host_binary=HOST) as independent:
        baseline = prepared()
        a, b = baseline.fork(), baseline.fork()
        session = baseline._session
        try:
            with pymysql.connect(**a.connection_info()) as connection, ThreadPoolExecutor(1) as workers:
                assert a.status()["active_connections"] == 1
                entered = threading.Event()
                original = a.status
                def observed_status():
                    value = original()
                    entered.set()
                    return value
                a.status = observed_status
                wait = workers.submit(a.wait_disconnected, 10)
                assert entered.wait(5) and not wait.done()
                # Host termination is deliberately process-wide, never an
                # assertion that one arbitrary guest can be forcibly reclaimed.
                os.kill(session._process.pid, signal.SIGKILL)
                with pytest.raises(mariamem.HostError):
                    wait.result(5)
            with pytest.raises(mariamem.HostError):
                baseline.fork()
            with pytest.raises(mariamem.HostError):
                b.status()
            assert sql(independent, "SELECT 1") == ((1,),)
        finally:
            a.close(); b.close(); baseline.close()
        assert session._process.poll() is not None
        assert not session.root.exists()


def test_explicit_other_binary_uses_private_handoff(tmp_path):
    binary = tmp_path / "alternate-host"
    shutil.copy2(HOST, binary)
    binary.chmod(0o755)
    with prepared() as baseline:
        with baseline.fork(host_binary=binary) as other:
            assert other.diagnostics["host_pid"] != baseline._session._process.pid
            initial(other)
            mutate(other, 1)
        with baseline.fork() as unchanged:
            initial(unchanged)
        assert not list(baseline._session.root.glob("handoff-*"))


def test_wait_on_one_database_does_not_delay_sibling_close():
    with prepared() as baseline:
        with baseline.fork() as waiting, baseline.fork() as sibling:
            connection = pymysql.connect(**waiting.connection_info())
            try:
                with ThreadPoolExecutor(2) as pool:
                    assert waiting.status()["active_connections"] == 1
                    pending = pool.submit(waiting.wait_disconnected, 10)
                    pool.submit(sibling.close).result(5)
                    assert not pending.done()
                    connection.close()
                    pending.result(5)
            finally:
                if connection.open:
                    connection.close()
            initial(waiting)


def test_real_fork_racing_baseline_close_preserves_started_children():
    baseline = prepared()
    session = baseline._session
    first = baseline.fork()
    gate = threading.Barrier(5)
    def fork():
        gate.wait()
        try:
            return baseline.fork()
        except (mariamem.HostError, ValueError) as error:
            assert "closed" in str(error).lower()
            return None
    with ThreadPoolExecutor(4) as pool:
        pending = [pool.submit(fork) for _ in range(4)]
        gate.wait()
        baseline.close()
        children = [first]
        try:
            initial(first)
            for future in pending:
                child = future.result(20)
                if child is not None:
                    children.append(child)
                    initial(child)
        finally:
            for child in children:
                child.close()
    assert session._process.poll() == 0
    assert not session.root.exists()


def test_mapped_child_resnapshot_preserves_independent_lineage(tmp_path):
    """A private handoff's mapping must not outlive its child via a new baseline."""
    alternate = tmp_path / "alternate-host"
    shutil.copy2(HOST, alternate)
    alternate.chmod(0o755)
    with mariamem.start(host_binary=HOST) as source:
        sql(source, "CREATE TABLE mapped_lineage(id INT PRIMARY KEY,value INT) ENGINE=InnoDB")
        sql(source, "INSERT INTO mapped_lineage VALUES(1,10)")
        source.wait_disconnected()
        with source.snapshot() as baseline:
            assert 1 <= baseline.max_forks <= 2147483647
            with baseline.fork(host_binary=alternate) as mapped:
                sql(mapped, "UPDATE mapped_lineage SET value=20 WHERE id=1")
                mapped.wait_disconnected()
                with mapped.snapshot() as derived:
                    assert 1 <= derived.max_forks <= 2147483647
                    with derived.fork() as child:
                        assert sql(child, "SELECT value FROM mapped_lineage WHERE id=1") == ((20,),)
                        sql(child, "UPDATE mapped_lineage SET value=30 WHERE id=1")
                    with derived.fork() as sibling:
                        assert sql(sibling, "SELECT value FROM mapped_lineage WHERE id=1") == ((20,),)
            with baseline.fork() as untouched:
                assert sql(untouched, "SELECT value FROM mapped_lineage WHERE id=1") == ((10,),)
            assert not list(baseline._session.root.glob("handoff-*"))


def test_startup_sql_mode_inheritance_live_resnapshot_transfer_and_unknown_rejection(tmp_path):
    mysql80 = "ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION"
    alternate = tmp_path / "alternate-host-sqlmode"
    shutil.copy2(HOST, alternate)
    alternate.chmod(0o755)

    # 1. Strict MySQL 8.0 mode across KeepDatabase, consuming Snapshot, multi-gen re-Snapshot, Live (+ Reset), and transfer_path.
    with mariamem.start(host_binary=HOST, sql_mode=mysql80) as source:
        assert sql(source, "SELECT @@SESSION.sql_mode") == ((mysql80,),)
        sql(source, "CREATE TABLE sm_items(d DATE NOT NULL, grp INT, val INT) ENGINE=InnoDB")
        source.wait_disconnected()

        with source.snapshot(keep_database=True, max_forks=2) as keep_base:
            with keep_base.fork() as kf:
                assert sql(kf, "SELECT @@SESSION.sql_mode") == ((mysql80,),)
            with keep_base.live() as live:
                assert sql(live, "SELECT @@SESSION.sql_mode") == ((mysql80,),)
                live.reset()
                assert sql(live, "SELECT @@SESSION.sql_mode") == ((mysql80,),)

        with source.snapshot(max_forks=2) as base1:
            # Cross-binary transfer_path fork + re-snapshot inheritance.
            with base1.fork(host_binary=alternate) as child1:
                assert sql(child1, "SELECT @@SESSION.sql_mode") == ((mysql80,),)
                child1.wait_disconnected()
                with child1.snapshot(max_forks=2) as base2:
                    with base2.fork() as grandchild:
                        assert sql(grandchild, "SELECT @@SESSION.sql_mode") == ((mysql80,),)

    # 2. Relaxed empty sql_mode ("") permits zero date, division by zero, and non-aggregated GROUP BY.
    with mariamem.start(host_binary=HOST, sql_mode="") as relaxed:
        assert sql(relaxed, "SELECT @@SESSION.sql_mode") == (("",),)
        sql(relaxed, "CREATE TABLE sm_relaxed(d DATE NOT NULL, grp INT, val INT) ENGINE=InnoDB")
        sql(relaxed, "INSERT INTO sm_relaxed VALUES('0000-00-00', 1, 1/0)")
        assert len(sql(relaxed, "SELECT val FROM sm_relaxed GROUP BY grp LIMIT 1")) == 1

    # 3. Unknown sql_mode on the SAME shared host session returns HostError(invalid_options, sql_mode, closed=False)
    #    without disturbing a sibling DB running on that same host process.
    with mariamem.start(host_binary=HOST, sql_mode="NO_ENGINE_SUBSTITUTION") as healthy:
        bad_log = healthy._session.root / "bad-sql-mode.log"
        with pytest.raises(mariamem.HostError) as err:
            healthy._session.request(
                "start",
                response_timeout=60,
                log_path=str(bad_log),
                query_timeout="30s",
                startup_timeout="120s",
                shutdown_timeout="30s",
                owned_log=True,
                sql_mode="NOT_A_REAL_SQL_MODE",
            )
        assert err.value.code == "invalid_options"
        assert err.value.stage == "sql_mode"
        assert err.value.closed is False
        assert healthy._session._process.poll() is None
        assert not bad_log.exists()
        assert sql(healthy, "SELECT @@SESSION.sql_mode") == (("NO_ENGINE_SUBSTITUTION",),)


def test_pytest_mariamem_options_sql_mode(tmp_path):
    mysql80 = "ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION"
    (tmp_path / "conftest.py").write_text(
        f"import pytest\n"
        f"@pytest.fixture(scope='session')\n"
        f"def mariamem_options():\n"
        f"    return {{'host_binary': {str(HOST)!r}, 'sql_mode': {mysql80!r}}}\n",
        encoding="utf-8",
    )
    (tmp_path / "test_suite.py").write_text(
        "import pymysql\n"
        "def test_sql_mode_from_options(mariamem_fork):\n"
        "    with pymysql.connect(**mariamem_fork.connection_info(), autocommit=True) as conn:\n"
        "        with conn.cursor() as cur:\n"
        "            cur.execute('SELECT @@SESSION.sql_mode')\n"
        f"            assert cur.fetchone() == ({mysql80!r},)\n",
        encoding="utf-8",
    )
    env = dict(os.environ, PYTHONPATH=str(Path(__file__).resolve().parents[1] / "python"))
    result = subprocess.run(
        [sys.executable, "-m", "pytest", "-p", "mariamem.pytest_plugin", str(tmp_path / "test_suite.py"), "-q"],
        cwd=tmp_path,
        env=env,
        capture_output=True,
        text=True,
        timeout=120,
    )
    assert result.returncode == 0, result.stdout + result.stderr
