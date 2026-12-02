"""Deterministic ownership/routing tests using a real framed-control subprocess.

File import validation remains at internal/snapshot; public persistence is gone.
"""
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import sys
import threading
import time

import pytest
import mariamem
from mariamem._session import Session


@pytest.fixture
def fake_host(tmp_path):
    path = tmp_path / "host"
    path.write_text("#!" + sys.executable + "\n" + r'''
import json,os,sys,threading,time
lock=threading.Lock();handles={};seq=0;release_slow=threading.Event();close_calls=[];reservations={};parents={};caps={};counts={'reserve':0}

def send(v):
 with lock:
  print(json.dumps(v),flush=True)

def call(r):
 global seq
 op=r['op'];out={'id':r.get('id'),'ok':True}
 if op=='cancel':return
 if op=='fork_reserve':
  with lock:
   counts['reserve']+=1
   parent=r['handle']
   if handles.get(parent)!='snapshot':out.update(ok=False,error={'code':'closed','stage':'fork_wait','message':'Snapshot is closed'},closed=False)
   elif sum(v==parent for v in parents.values())+sum(v==parent for v in reservations.values())>=caps[parent]:out.update(full=True,max_forks=caps[parent],occupied_slots=sum(v==parent for v in parents.values())+sum(v==parent for v in reservations.values()))
   else:seq+=1;token=f'{seq:032x}';reservations[token]=parent;out.update(full=False,reservation=token)
  send(out);return
 if op=='fork_cancel':
  with lock:reservations.pop(r.get('reservation'),None)
  send(out);return
 if op=='handoff':
  os.mkdir(r['transfer_path']);payload=os.path.join(r['transfer_path'],'payload');os.mkdir(payload)
  out.update(lease=r['reservation'],transfer_path=payload,closed=False);send(out);return
 if op=='handoff_release':
  with lock:reservations.pop(r['reservation'],None)
  out.update(disposed=True);send(out);return
 if op=='invalid':send({'id':999999,'ok':True});return
 if op=='malformed':send([]);return
 if op=='bad_error':send({'id':r['id'],'ok':False,'error':'broken'});return
 if op in ('start','fork') and r.get('log_path','').endswith('reject-startup'):
  out.update(ok=False,error={'code':'guest_start','stage':'guest_launch','message':'injected guest startup failure'})
  send(out);return
 if op in ('slow','late_database','late_snapshot'):release_slow.wait(5)
 if r.get('gate_reply'):release_slow.wait(5)
 if op=='release_slow':release_slow.set()
 if op in ('start','fork','late_database'):
  with lock:seq+=1;h=seq;handles[h]='db'
  if op=='fork':
   with lock:parents[h]=r['handle'];reservations.pop(r.get('reservation'),None)
  if r.get('log_path'):open(r['log_path'],'x').write('db log\n')
  out['database']={'handle':h,'id':str(h).zfill(32),'host':'127.0.0.1','port':3000+h,'user':'root','password':'','database':'test','pid':os.getpid(),'runtime_pid':os.getpid(),'capabilities':['snapshot','fork'],'max_connections':16}
 elif op in ('snapshot','late_snapshot'):
  keep=r.get('keep_database',False)
  with lock:
   seq+=1;h=seq;handles[h]='snapshot';caps[h]=r.get('max_forks') or 2
   if not keep:handles.pop(r.get('handle'),None);parents.pop(r.get('handle'),None)
  out.update(snapshot=h,closed=not keep,disposed=not keep,max_forks=caps[h])
 elif op in ('db_close','snapshot_close'):
  with lock:
   close_calls.append({'op':op,'handle':r['handle']});handles.pop(r['handle'],None);parents.pop(r['handle'],None)
   for token in [k for k,v in reservations.items() if v==r['handle']]:reservations.pop(token,None)
  out.update(closed=True,disposed=True)
 elif op=='status':out.update(state='ready',active_connections=0,busy=False)
 elif op=='logs':out['logs']='log tail'
 elif op=='stats':
  with lock:out.update(handles=len(handles),handle_types=dict(handles),close_calls=list(close_calls),reserve_calls=counts['reserve'],reservations=len(reservations))
 elif op=='shutdown':send(out);os._exit(0)
 send(out)
print(json.dumps({'event':'ready','protocol':2,'capabilities':['fork-limit-v1'],'guest_sha256':'guest','pid':os.getpid()}),flush=True)
threads=[]
for line in sys.stdin:
 r=json.loads(line);t=threading.Thread(target=call,args=(r,));threads.append(t);t.start()
for t in threads:t.join()
''')
    path.chmod(0o755)
    return path


def test_public_persistence_removed(fake_host):
    assert not hasattr(mariamem, "load_snapshot")
    assert not hasattr(mariamem.Database, "snapshot_to")
    assert not hasattr(mariamem.Snapshot, "open")
    with pytest.raises(TypeError, match="handle"):
        mariamem.start(host_binary=fake_host, snapshot="saved")
    with pytest.raises(TypeError, match="Database.snapshot"):
        mariamem.Snapshot("saved")


def test_ownership_consumption_and_last_owner_reaps(fake_host):
    root = mariamem.start(host_binary=fake_host)
    session = root._session
    baseline = root.snapshot()
    assert root.closed and session._process.poll() is None
    first, second = baseline.fork(), baseline.fork()
    assert first.diagnostics["host_pid"] == second.diagnostics["host_pid"]
    assert first.connection_info()["port"] != second.connection_info()["port"]
    baseline.close()
    first.close()
    assert second.status()["state"] == "ready"
    assert session._process.poll() is None
    second.close()
    assert session._process.poll() == 0
    assert not session.root.exists()
    assert not session._reader.is_alive()
    baseline.close()
    with pytest.raises(ValueError, match="closed"):
        baseline.fork()


def test_keep_database_rejects_an_older_host_without_closing_it(fake_host):
    with mariamem.start(host_binary=fake_host) as root:
        with pytest.raises(mariamem.HostError, match="keep-database-v1") as caught:
            root.snapshot(keep_database=True)
        assert caught.value.code == "unsupported"
        assert not caught.value.closed
        assert root.status()["state"] == "ready"


def test_keep_database_preserves_source_and_disposes_unadopted_baseline(fake_host, monkeypatch):
    source = fake_host.read_text().replace(
        "'capabilities':['fork-limit-v1']", "'capabilities':['fork-limit-v1','keep-database-v1']")
    fake_host.write_text(source)
    with mariamem.start(host_binary=fake_host) as root:
        with root.snapshot(keep_database=True, max_forks=1) as baseline:
            assert not root.closed
            assert baseline.max_forks == 1
            assert root._session.request("stats")["handles"] == 2
        assert root.status()["state"] == "ready"

        def reject(*args):
            raise ValueError("baseline adoption failed")

        monkeypatch.setattr(mariamem.Snapshot, "_from_host", reject)
        with pytest.raises(ValueError, match="baseline adoption failed"):
            root.snapshot(keep_database=True)
        assert root._session.request("stats")["handles"] == 1
        assert root.status()["state"] == "ready"


def test_independent_roots_own_independent_hosts(fake_host):
    with mariamem.start(host_binary=fake_host) as a, mariamem.start(host_binary=fake_host) as b:
        assert a.diagnostics["host_pid"] != b.diagnostics["host_pid"]
        a.close()
        assert b.status()["state"] == "ready"


def test_out_of_order_responses_do_not_serialize_other_requests(fake_host):
    session = Session(fake_host)
    session.retain()
    try:
        with ThreadPoolExecutor(2) as pool:
            slow = pool.submit(session.request, "slow")
            fast = pool.submit(session.request, "stats")
            assert fast.result(2)["handles"] == 0
            assert not slow.done()
            session.request("release_slow")
            assert slow.result(2)["ok"]
    finally:
        session.release()


def test_host_death_wakes_request_submission_waiters(fake_host, monkeypatch):
    release_writer = threading.Event()
    first_queued = threading.Event()
    second_submitting = threading.Event()
    write = Session._write
    enqueue = Session._enqueue

    def paused_writer(session):
        release_writer.wait(10)
        write(session)

    def observed_enqueue(session, task):
        if task.identifier == 2:
            second_submitting.set()
        enqueue(session, task)
        if task.identifier == 1:
            first_queued.set()

    monkeypatch.setattr(Session, "_write", paused_writer)
    monkeypatch.setattr(Session, "_enqueue", observed_enqueue)
    session = Session(fake_host)
    session.retain()
    try:
        with ThreadPoolExecutor(2) as pool:
            first = pool.submit(session.request, "stats")
            assert first_queued.wait(2)
            second = pool.submit(session.request, "stats")
            assert second_submitting.wait(2)
            session._process.kill()

            for future in (first, second):
                with pytest.raises(mariamem.HostError) as error:
                    future.result(2)
                assert error.value.closed and error.value.code == "unusable"
            assert not session._pending
    finally:
        release_writer.set()
        session.release()


@pytest.mark.parametrize("operation", ["late_database", "late_snapshot"])
def test_timeout_collects_late_created_handles_without_killing_other_owner(fake_host, operation):
    session = Session(fake_host)
    session.retain()
    try:
        with pytest.raises(TimeoutError):
            session.request(operation, response_timeout=.01)
        assert session.request("stats")["handles"] == 0
        session.request("release_slow")
        until = time.monotonic() + 3
        while True:
            with session._lock:
                drained = not session._pending and session._refs == 1
            if drained:
                break
            assert time.monotonic() < until
            time.sleep(.01)
        assert session.request("stats")["handles"] == 0
        assert session._process.poll() is None
    finally:
        session.release()


@pytest.mark.parametrize("operation", ["invalid", "malformed", "bad_error"])
def test_protocol_failure_wakes_all_waiters_and_stays_within_lineage(fake_host, operation):
    with mariamem.start(host_binary=fake_host) as other:
        session = Session(fake_host)
        session.retain()
        try:
            with ThreadPoolExecutor(2) as pool:
                slow = pool.submit(session.request, "slow")
                invalid = pool.submit(session.request, operation)
                for future in (slow, invalid):
                    with pytest.raises(mariamem.HostError) as error:
                        future.result(2)
                    assert error.value.closed and error.value.code == "unusable"
            assert other.status()["state"] == "ready"
        finally:
            session.release()


@pytest.mark.parametrize("key", ["query_timeout", "startup_timeout", "shutdown_timeout"])
@pytest.mark.parametrize("value", [0, -1, float('inf'), float('nan'), '1'])
def test_invalid_options_rejected_without_host_launch(key, value):
    with pytest.raises(ValueError, match="positive"):
        mariamem.start(**{key:value})


def test_child_close_discards_default_log_but_keeps_tail(fake_host):
    with mariamem.start(host_binary=fake_host) as root:
        with root.snapshot() as baseline:
            child = baseline.fork()
            path = child.log_path
            assert path.exists()
            child.close()
            assert not path.exists()
            assert "db log" in child.logs
            assert baseline._session._process.poll() is None


def test_unreturned_child_is_closed_when_ready_adoption_fails(fake_host, monkeypatch):
    with mariamem.start(host_binary=fake_host) as root:
        with root.snapshot() as baseline:
            session = baseline._session
            original = session.request
            def incomplete(operation, *args, **kwargs):
                reply = original(operation, *args, **kwargs)
                if operation == "fork":
                    del reply["database"]["capabilities"]
                return reply
            monkeypatch.setattr(session, "request", incomplete)
            with pytest.raises(KeyError, match="capabilities"):
                baseline.fork()
            assert session.request("stats")["handles"] == 1
            assert session._process.poll() is None


def test_snapshot_accepts_no_path_argument():
    # Argument binding rejects these before any DB or host access.
    db = mariamem.Database.__new__(mariamem.Database)
    with pytest.raises(TypeError):
        db.snapshot("saved")
    with pytest.raises(TypeError):
        db.snapshot(path="saved")
    with pytest.raises(TypeError):
        db.snapshot(destination="saved")


def test_reader_start_failure_reaps_launched_host(fake_host, monkeypatch):
    import subprocess
    import threading
    created = []
    original = subprocess.Popen
    def launch(*args, **kwargs):
        process = original(*args, **kwargs)
        created.append((process, Path(kwargs["env"]["TMPDIR"])))
        return process
    def reject(thread):
        raise RuntimeError("injected reader startup failure")
    monkeypatch.setattr(subprocess, "Popen", launch)
    monkeypatch.setattr(threading.Thread, "start", reject)
    with pytest.raises(RuntimeError, match="reader startup"):
        Session(fake_host)
    process, scratch = created[0]
    assert process.poll() is not None
    assert process.stdin.closed and process.stdout.closed
    assert not scratch.exists()


def test_invalid_log_path_rejected_before_host_creation(monkeypatch):
    import subprocess
    def unexpected(*args, **kwargs):
        pytest.fail("invalid log path launched a host")
    monkeypatch.setattr(subprocess, "Popen", unexpected)
    with pytest.raises(TypeError):
        mariamem.start(log_path=object())


def test_host_log_open_failure_removes_owned_scratch(fake_host, monkeypatch):
    import tempfile
    created = []
    original_temp = tempfile.TemporaryDirectory
    original_open = Path.open
    def temporary(*args, **kwargs):
        value = original_temp(*args, **kwargs)
        created.append(Path(value.name))
        return value
    def reject(path, *args, **kwargs):
        if path.name == "host.log":
            raise OSError("injected log-open failure")
        return original_open(path, *args, **kwargs)
    monkeypatch.setattr(tempfile, "TemporaryDirectory", temporary)
    monkeypatch.setattr(Path, "open", reject)
    with pytest.raises(mariamem.HostError, match="log-open failure"):
        Session(fake_host)
    assert len(created) == 1 and not created[0].exists()


def test_child_start_failure_keeps_closed_flag_and_preserves_baseline(fake_host, tmp_path):
    with mariamem.start(host_binary=fake_host) as root:
        with root.snapshot() as baseline:
            with pytest.raises(mariamem.HostError) as failed:
                baseline.fork(log_path=tmp_path / "reject-startup")
            assert failed.value.closed
            assert failed.value.code == "guest_start"
            assert failed.value.stage == "guest_launch"
            assert baseline._session.request("stats")["handles"] == 1
            with baseline.fork() as child:
                assert child.status()["state"] == "ready"


@pytest.mark.parametrize("operation", ["start", "fork", "snapshot", "status", "db_close", "snapshot_close"])
@pytest.mark.parametrize("phase", ["before_reply", "reply_ready"])
def test_interrupt_existing_requests_reclaims_once_and_preserves_sibling(fake_host, monkeypatch, operation, phase):
    import mariamem._session as module
    session = Session(fake_host)
    session.retain()
    try:
        source = session.request("start")["database"]["handle"]
        baseline = session.request("snapshot", handle=source)["snapshot"]
        sibling = session.request("fork", handle=baseline)["database"]["handle"]
        target = baseline
        expected = {str(baseline): "snapshot", str(sibling): "db"}
        if operation in ("snapshot", "db_close", "status"):
            target = session.request("fork", handle=baseline)["database"]["handle"]
            if operation == "status":
                expected[str(target)] = "db"
        elif operation == "snapshot_close":
            db = session.request("fork", handle=baseline)["database"]["handle"]
            target = session.request("snapshot", handle=db)["snapshot"]
        if phase == "reply_ready":
            session.request("release_slow")
        original = module._Reply
        caller = threading.current_thread()
        class InterruptReply(original):
            def __init__(self):
                super().__init__()
                if threading.current_thread() is not caller:
                    return
                wait = self.ready.wait
                def interrupted(timeout=None):
                    if phase == "reply_ready":
                        assert wait(3), "reply did not reach the already-ready boundary"
                    raise KeyboardInterrupt("injected request interruption")
                self.ready.wait = interrupted
        with monkeypatch.context() as patch:
            patch.setattr(module, "_Reply", InterruptReply)
            with pytest.raises(KeyboardInterrupt, match="injected"):
                session.request(operation, handle=target, gate_reply=True)
        session.request("release_slow")
        until = time.monotonic() + 3
        while True:
            stats = session.request("stats")
            with session._lock:
                settled = not session._pending and session._refs == 1
            if settled and stats["handle_types"] == expected:
                break
            assert time.monotonic() < until, (stats, session._refs)
            time.sleep(.005)
        calls = stats["close_calls"]
        if operation in ("start", "fork", "snapshot"):
            assert len(calls) == 1, calls
            assert calls[0]["op"] == ("snapshot_close" if operation == "snapshot" else "db_close")
            assert str(calls[0]["handle"]) not in expected
        elif operation in ("db_close", "snapshot_close"):
            assert calls == [{"op": operation, "handle": target}]
        else:
            assert calls == []
        assert session.request("status", handle=sibling)["state"] == "ready"
        assert not session.failed and session._process.poll() is None
    finally:
        session.release()
    assert session._process.poll() == 0 and not session.root.exists()
    assert not session._reader.is_alive()


@pytest.mark.parametrize("value", [123, True, ["STRICT_TRANS_TABLES"], {"a": 1}])
def test_sql_mode_rejects_non_string_without_host_launch(value):
    with pytest.raises(TypeError, match="sql_mode"):
        mariamem.start(sql_mode=value)


@pytest.mark.parametrize("value", [
    " ",
    ",",
    ",NO_ENGINE_SUBSTITUTION",
    "NO_ENGINE_SUBSTITUTION,",
    "STRICT_TRANS_TABLES,,NO_ZERO_DATE",
    "STRICT_TRANS_TABLES\n",
    "4",
    "ANSI_QUOTES",
    "ansi_quotes",
    "NO_BACKSLASH_ESCAPES",
    "ORACLE",
    "EMPTY_STRING_IS_NULL",
    "ANSI",
    "POSTGRESQL",
    "MSSQL",
    "DB2",
    "MAXDB",
    "\ud800",
    "STRICT_TRANS_TABLES,\ud800",
    "A" * 4097,
])
def test_sql_mode_invalid_or_forbidden_rejected_without_host_launch(value):
    with pytest.raises(mariamem.HostError) as err:
        mariamem.start(sql_mode=value)
    assert err.value.code == "invalid_options"
    assert err.value.stage == "sql_mode"
    assert err.value.closed is False


def test_sql_mode_unsupported_host_capability_on_start_and_cross_binary_fork(fake_host, tmp_path):
    # 1. Ordinary start against host lacking sql-mode-v1 fails cleanly with no leaked session.
    with pytest.raises(mariamem.HostError) as err:
        mariamem.start(host_binary=fake_host, sql_mode="")
    assert err.value.code == "unsupported"
    assert err.value.stage == "start_options"
    assert err.value.closed is False

    # 2. Cross-binary fork from sql_mode snapshot onto older host lacking sql-mode-v1
    #    must fail BEFORE handoff and release reservation via fork_cancel.
    new_host = tmp_path / "new-host"
    new_host.write_text(fake_host.read_text().replace(
        "'capabilities':['fork-limit-v1']", "'capabilities':['fork-limit-v1','sql-mode-v1']"))
    new_host.chmod(0o755)
    with mariamem.start(host_binary=new_host, sql_mode="no_engine_substitution") as root:
        assert root._sql_mode == "NO_ENGINE_SUBSTITUTION"
        with root.snapshot(max_forks=1) as baseline:
            assert baseline._sql_mode == "NO_ENGINE_SUBSTITUTION"
            # Overriding sql_mode on fork/Database(snapshot=...) is rejected.
            with pytest.raises(ValueError, match="Snapshot"):
                baseline.fork(sql_mode="")
            with pytest.raises(ValueError, match="Snapshot"):
                baseline.fork(sql_mode=None)
            with pytest.raises(ValueError, match="Snapshot"):
                mariamem.Database(snapshot=baseline, sql_mode="")

            with pytest.raises(mariamem.HostError) as err:
                baseline.fork(host_binary=fake_host)
            assert err.value.code == "unsupported"
            assert err.value.stage == "start_options"
            assert err.value.closed is False
            stats = baseline._session.request("stats")
            assert stats["reservations"] == 0
            assert not list(baseline._session.root.glob("handoff-*"))


@pytest.mark.parametrize("closed_flag", [False, True])
def test_sql_mode_host_invalid_options_preserves_closed_state(fake_host, closed_flag):
    source = fake_host.read_text().replace(
        "'capabilities':['fork-limit-v1']", "'capabilities':['fork-limit-v1','sql-mode-v1']"
    ).replace(
        "if op in ('start','fork','late_database'):",
        f"if op=='start' and r.get('sql_mode')=='NOT_A_REAL_SQL_MODE':\n  out['ok']=False;out['closed']={closed_flag!r};out['error']={{'code':'invalid_options','stage':'sql_mode','message':'errno 1231'}}\n elif op in ('start','fork','late_database'):",
    )
    fake_host.write_text(source)
    with pytest.raises(mariamem.HostError) as err:
        mariamem.start(host_binary=fake_host, sql_mode="NOT_A_REAL_SQL_MODE")
    assert err.value.code == "invalid_options"
    assert err.value.stage == "sql_mode"
    assert err.value.closed is closed_flag
