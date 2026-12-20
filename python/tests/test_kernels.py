from cyberpunk_shared.kernels import CUT, MAX_STREAM, Run, find_uv, venv_python


def msg(kind, **content):
    return {'msg_type': kind, 'content': content}


def test_run_collects_outputs_until_idle():
    r = Run(path='a.py', kernel='k')
    assert not r.handle(msg('stream', name='stdout', text='1\n'))
    r.handle(msg('stream', name='stdout', text='2\n'))
    r.handle(msg('execute_result', data={'text/plain': '3'}, execution_count=4))
    assert r.handle(msg('status', execution_state='idle'))
    assert r.state == 'done'
    assert r.outputs[0] == {'output_type': 'stream', 'name': 'stdout', 'text': '1\n2\n'}
    assert r.outputs[1]['execution_count'] == 4
    assert r.public()['root'] == ''


def test_run_cuts_long_streams_and_marks_errors():
    r = Run(path='a.py', kernel='k', root='/p')
    r.handle(msg('stream', name='stdout', text='x' * (MAX_STREAM + 10)))
    assert r.outputs[0]['text'].startswith(CUT) and len(r.outputs[0]['text']) == len(CUT) + MAX_STREAM
    r.handle(msg('error', ename='KeyboardInterrupt', evalue='', traceback=[]))
    r.handle(msg('status', execution_state='idle'))
    assert r.state == 'interrupted' and r.public()['root'] == '/p'


def test_find_uv_prefers_given_path(tmp_path):
    uv = tmp_path / 'uv'
    uv.write_text('')
    assert find_uv(str(uv)) == str(uv)
    assert find_uv(None, str(tmp_path / 'missing')) != str(tmp_path / 'missing')
    assert venv_python(tmp_path).name.startswith('python')
