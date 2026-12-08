import os
from pathlib import Path
import shutil
import subprocess
import sys

import pytest

import mariamem
from mariamem import HostError
from mariamem.snapshot import Snapshot


def test_server_options_type_validation():
    for bad in ("innodb_snapshot_isolation=OFF", 123, ["innodb_snapshot_isolation"]):
        with pytest.raises(ValueError, match="mapping"):
            mariamem.start(server_options=bad)
    for bad in ({1: "OFF"}, {"innodb_snapshot_isolation": False}, {"innodb_snapshot_isolation": 0}):
        with pytest.raises(ValueError, match="str"):
            mariamem.start(server_options=bad)


def test_server_options_rejects_fork_override_and_missing_capability(monkeypatch, tmp_path):
    class FakeSession:
        def __init__(self, binary):
            self.binary = str(Path(binary).absolute())
            self.capabilities = ("live-v1", "fork-limit-v1", "keep-database-v1")
            self.guest_identity = "fake-sha"
            self.root = tmp_path
            self.failed = False
            self.released = 0
            self._lock = __import__("threading").RLock()
            self._handoffs = []

        def retain(self):
            pass

        def release(self):
            self.released += 1

        def _finish(self, force=False):
            pass

    monkeypatch.setattr(mariamem, "resolve", lambda *a, **kw: {"host_binary": str(tmp_path / "fake-host")})
    monkeypatch.setattr("mariamem._session.Session", FakeSession)

    with pytest.raises(HostError) as exc_info:
        mariamem.start(server_options={"innodb_snapshot_isolation": "OFF"})
    assert exc_info.value.code == "unsupported"
    assert exc_info.value.stage == "startup_options"
    assert exc_info.value.closed is False

    fake = FakeSession(tmp_path / "fake-host")
    snap = Snapshot._from_host(fake, 1, {"host_binary": str(tmp_path / "fake-host")}, 2,
                               server_options={"innodb_snapshot_isolation": "OFF"})
    with pytest.raises(ValueError, match="overridden on fork"):
        snap.fork(server_options={"innodb_snapshot_isolation": "ON"})
    with pytest.raises(ValueError, match="overridden on fork"):
        snap.fork(server_options={})
    with pytest.raises(ValueError, match="overridden on fork"):
        mariamem.Database(snapshot=snap, server_options={"innodb_snapshot_isolation": "ON"})


def _check_snapshot_isolation(info, expected):
    pymysql = pytest.importorskip("pymysql")
    conn1 = pymysql.connect(**info, autocommit=False)
    conn2 = pymysql.connect(**info, autocommit=False)
    try:
        with conn1.cursor() as cur:
            cur.execute("SELECT @@GLOBAL.innodb_snapshot_isolation, @@SESSION.innodb_snapshot_isolation")
            assert cur.fetchone() == (expected, expected)
            cur.execute("CREATE TABLE IF NOT EXISTS py_si_test (id INT PRIMARY KEY, v INT) ENGINE=InnoDB")
            cur.execute("REPLACE INTO py_si_test VALUES (1, 10)")
            conn1.commit()
            cur.execute("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ")
            cur.execute("START TRANSACTION")
            cur.execute("SELECT v FROM py_si_test WHERE id = 1")
            assert cur.fetchone() == (10,)
        with conn2.cursor() as cur2:
            cur2.execute("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ")
            cur2.execute("START TRANSACTION")
            cur2.execute("UPDATE py_si_test SET v = 20 WHERE id = 1")
            conn2.commit()
        with conn1.cursor() as cur:
            if expected == 1:
                with pytest.raises(pymysql.err.OperationalError) as exc:
                    cur.execute("UPDATE py_si_test SET v = 30 WHERE id = 1")
                assert exc.value.args[0] == 1020
                conn1.rollback()
            else:
                cur.execute("UPDATE py_si_test SET v = 30 WHERE id = 1")
                conn1.commit()
                cur.execute("SELECT v FROM py_si_test WHERE id = 1")
                assert cur.fetchone() == (30,)
    finally:
        conn1.close()
        conn2.close()


@pytest.mark.skipif(not os.environ.get("MARIAMEM_TEST_HOST"), reason="MARIAMEM_TEST_HOST not set")
def test_real_host_server_options_lifecycle(tmp_path):
    host = os.environ["MARIAMEM_TEST_HOST"]

    # Invalid option rejected before guest startup.
    with pytest.raises(HostError) as exc_info:
        mariamem.start(host_binary=host, server_options={"unsupported_key": "OFF"})
    assert exc_info.value.code == "invalid_options"
    assert exc_info.value.stage == "startup_options"
    assert exc_info.value.closed is False

    # Default remains ON (errno 1020).
    with mariamem.start(host_binary=host, server_options={}) as default_db:
        _check_snapshot_isolation(default_db.connection_info(), 1)

    # Opt-in OFF inherited across snapshot -> fork, live + reset, and cross-binary transfer_path.
    with mariamem.start(host_binary=host, server_options={"innodb_snapshot_isolation": "OFF"}) as db:
        _check_snapshot_isolation(db.connection_info(), 0)
        db.wait_disconnected()
        with db.snapshot(max_forks=3) as snap:
            with pytest.raises(ValueError, match="overridden on fork"):
                snap.fork(server_options={"innodb_snapshot_isolation": "ON"})

            with snap.fork() as child:
                _check_snapshot_isolation(child.connection_info(), 0)

            with snap.live() as live:
                _check_snapshot_isolation(live.connection_info(), 0)
                live.reset()
                _check_snapshot_isolation(live.connection_info(), 0)

            # Cross-binary handoff via transfer_path.
            alt_host = tmp_path / Path(host).name
            shutil.copy2(host, alt_host)
            with snap.fork(host_binary=str(alt_host)) as remote_child:
                _check_snapshot_isolation(remote_child.connection_info(), 0)
