"""Jupyter kernel runs and sessions, shared by the apps' kernel pools.

A Run is one execution. Its outputs use the nbformat shape, so notebooks can store them as they
are. A Session is one running kernel: a reader thread hands each iopub message to the run that
sent it. Each app keeps its own pool, since a vault and a project key their kernels differently.
"""
import os
import queue
import shutil
import threading
import time
import uuid
from collections.abc import Callable
from dataclasses import dataclass, field
from pathlib import Path

from jupyter_client.manager import KernelManager

MAX_RUNS = 500
MAX_STREAM = 500_000
CUT = '[earlier output cut]\n'
FINISHED = ('done', 'error', 'interrupted')


class KernelError(RuntimeError):
    pass


@dataclass
class Run:
    path: str
    kernel: str
    root: str = ''
    id: str = field(default_factory=lambda: uuid.uuid4().hex[:12])
    state: str = 'queued'  # queued, starting, running, done, error, interrupted
    step: str = ''
    error: str = ''
    execution_count: int | None = None
    outputs: list[dict] = field(default_factory=list)
    version: int = 0
    _clear_on_next: bool = False
    _displays: dict[str, int] = field(default_factory=dict)
    _cond: threading.Condition = field(default_factory=threading.Condition)

    def public(self) -> dict:
        return {'id': self.id, 'root': self.root, 'path': self.path, 'kernel': self.kernel, 'state': self.state, 'step': self.step,
                'error': self.error, 'execution_count': self.execution_count, 'outputs': self.outputs,
                'version': self.version}

    def wait(self, since: int, timeout: float) -> dict:
        """Return once the run has moved past `since`, or the timeout passes."""
        with self._cond:
            self._cond.wait_for(lambda: self.version > since or self.state in FINISHED, timeout)
            return self.public()

    def update(self, **changes) -> None:
        with self._cond:
            for k, v in changes.items():
                setattr(self, k, v)
            self.version += 1
            self._cond.notify_all()

    def finish(self, state: str, error: str = '') -> None:
        if self.state not in FINISHED:
            self.update(state=state, step='', error=error)

    def handle(self, msg: dict) -> bool:
        """Apply one iopub message. True once the kernel is idle again, so the run is over."""
        kind, c = msg['msg_type'], msg['content']
        with self._cond:
            if kind == 'status':
                if c.get('execution_state') != 'idle':
                    return False
                errors = [o for o in self.outputs if o['output_type'] == 'error']
                self.state = ('interrupted' if errors and errors[-1].get('ename') == 'KeyboardInterrupt'
                              else 'error' if errors else 'done')
                self.step = ''
            elif kind == 'execute_input':
                self.execution_count = c.get('execution_count')
            elif kind == 'clear_output':
                if c.get('wait'):
                    self._clear_on_next = True
                else:
                    self._clear()
            elif kind == 'update_display_data':
                i = self._displays.get(c.get('transient', {}).get('display_id', ''))
                if i is None or i >= len(self.outputs):
                    return False
                self.outputs[i] = {**self.outputs[i], 'data': c['data'], 'metadata': c.get('metadata', {})}
            elif kind in ('stream', 'display_data', 'execute_result', 'error'):
                if self._clear_on_next:
                    self._clear()
                self._add(kind, c)
            else:
                return False
            self.version += 1
            self._cond.notify_all()
            return self.state in FINISHED

    def _clear(self) -> None:
        self.outputs = []
        self._displays = {}
        self._clear_on_next = False

    def _add(self, kind: str, c: dict) -> None:
        if kind == 'stream':
            last = self.outputs[-1] if self.outputs else None
            if last and last['output_type'] == 'stream' and last['name'] == c['name']:
                last['text'] += c['text']
            else:
                last = {'output_type': 'stream', 'name': c['name'], 'text': c['text']}
                self.outputs.append(last)
            if len(last['text']) > MAX_STREAM:
                last['text'] = CUT + last['text'][-MAX_STREAM:]
        elif kind == 'error':
            self.outputs.append({'output_type': 'error', 'ename': c.get('ename', ''),
                                 'evalue': c.get('evalue', ''), 'traceback': c.get('traceback', [])})
        else:
            out = {'output_type': kind, 'data': c.get('data', {}), 'metadata': c.get('metadata', {})}
            if kind == 'execute_result':
                out['execution_count'] = c.get('execution_count')
            if display_id := c.get('transient', {}).get('display_id'):
                self._displays[display_id] = len(self.outputs)
            self.outputs.append(out)


class Session:
    """One running kernel. A reader thread hands each iopub message to the run that sent it.

    ZeroMQ sockets aren't thread-safe. Only the reader touches the iopub and shell sockets,
    except during a restart or shutdown, when the reader is paused or stopped first.
    """

    def __init__(self, path: str, kernel: str, km: KernelManager, on_death: Callable[['Session'], None]):
        self.path, self.kernel, self.km = path, kernel, km
        self.kc = km.client()
        self.kc.start_channels()
        self.kc.wait_for_ready(timeout=60)
        self.lock = threading.Lock()
        self.runs: dict[str, Run] = {}
        self.last_used = time.monotonic()
        self.closed = False
        self._on_death = on_death
        self._pause = threading.Event()
        self._paused = threading.Event()
        self._reader = threading.Thread(target=self._read, daemon=True, name=f'iopub {path}')
        self._reader.start()

    def execute(self, run: Run, code: str) -> None:
        # Hold the lock until the run is registered, so the reader can't drop its first messages.
        with self.lock:
            msg_id = self.kc.execute(code, allow_stdin=False, store_history=True)
            self.runs[msg_id] = run
            self.last_used = time.monotonic()
            run.update(state='running', step='')

    @property
    def busy(self) -> bool:
        return bool(self.runs)

    def restart(self) -> None:
        self._pause.set()
        try:
            if not self._paused.wait(5):
                raise KernelError('The kernel is not answering. Try again.')
            with self.lock:
                self._end_runs('error', 'The kernel restarted.')
                self.km.restart_kernel(now=True)
                self.kc.wait_for_ready(timeout=60)
                self.last_used = time.monotonic()
        finally:
            self._paused.clear()
            self._pause.clear()

    def shutdown(self) -> None:
        self.closed = True
        if self._reader is not threading.current_thread():
            self._reader.join(5)
        with self.lock:
            self._end_runs('error', 'The kernel stopped.')
        try:
            self.kc.stop_channels()
            self.km.shutdown_kernel(now=True)
        except Exception:  # noqa: BLE001  shutting down anyway
            pass

    def _end_runs(self, state: str, error: str) -> None:
        for run in self.runs.values():
            run.finish(state, error)
        self.runs.clear()

    def _read(self) -> None:
        while not self.closed:
            if self._pause.is_set():
                self._paused.set()
                time.sleep(0.05)
                continue
            try:
                msg = self.kc.get_iopub_msg(timeout=0.5)
            except queue.Empty:
                self._drain_shell()
                with self.lock:  # a restart holds the lock, so it never looks like a death
                    dead = not self.closed and not self.km.is_alive()
                    if dead:
                        self._end_runs('error', 'The kernel stopped. Run again to start a new one.')
                if dead:
                    self._on_death(self)
                    return
                continue
            except Exception:  # noqa: BLE001  channels closed during shutdown
                if self.closed:
                    return
                raise
            parent = msg.get('parent_header', {}).get('msg_id')
            with self.lock:
                run = self.runs.get(parent)
                if run and run.handle(msg):
                    del self.runs[parent]
                    self.last_used = time.monotonic()

    def _drain_shell(self) -> None:
        """Execute replies pile up otherwise. The iopub stream already says everything they do."""
        try:
            while True:
                self.kc.get_shell_msg(timeout=0)
        except queue.Empty:
            pass
        except Exception:  # noqa: BLE001
            pass



def find_uv(*first: str | None) -> str:
    """uv's path, or '': the given paths first, then PATH and where uv's installers put it."""
    for path in (*first, shutil.which('uv'), '~/.local/bin/uv', '~/.cargo/bin/uv'):
        if path and Path(path).expanduser().is_file():
            return str(Path(path).expanduser())
    return ''


def venv_python(venv: Path) -> Path:
    return venv / ('Scripts/python.exe' if os.name == 'nt' else 'bin/python')
