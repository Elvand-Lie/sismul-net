"""Restart-recovery rehearsal for the WSL prototype node (needs owner approval: it
stops WSL, which briefly takes down the node, Docker in WSL and the Windows tunnel).

    python scripts/restart-rehearsal.py

1. One device stays active through the restarts; another is created and one is
   revoked while the node is down, so they must wait as pending/revoking with an error.
2. `wsl --terminate` (distribution restart; the kernel keeps the old wg0) and then
   `wsl --shutdown` (full VM restart). The demo launcher brings everything back.
3. Checks that the node restores managed peers, the reconciler completes the waiting
   changes, and the control plane survives its own restart.
"""
import html
import importlib.util
import os
import subprocess
import sys
import time

spec = importlib.util.spec_from_file_location('e2e', os.path.join(os.path.dirname(__file__), 'live-e2e.py'))
e2e = importlib.util.module_from_spec(spec)
spec.loader.exec_module(e2e)
record, Browser, wsl_root, wait_state = e2e.record, e2e.Browser, e2e.wsl_root, e2e.wait_state
LAUNCHER = os.path.join(os.path.dirname(__file__), 'windows', 'Start-Demo.ps1')


def launcher(*args):
    # Log to a file, not a pipe: the launcher starts the control plane with inherited
    # handles, so a pipe would stay open for the app's lifetime.
    log = os.path.join(os.path.dirname(__file__), '..', 'tmp', 'final', 'launcher.log')
    with open(log, 'w') as out:
        code = subprocess.run(['powershell', '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', LAUNCHER, *args],
                              stdout=out, stderr=subprocess.STDOUT, timeout=600).returncode
    with open(log, errors='replace') as out:
        return code == 0, out.read().strip().splitlines()[-1:]


def node_keys():
    return wsl_root('wg', 'show', 'wg0', 'peers').stdout.split()


def create(admin, name):
    status, headers, _ = admin.request('POST', '/devices', {'name': name, 'kind': 'desktop', 'region': e2e.NODE, 'tunnel': 'split', 'csrf': admin.csrf()})
    return next((v for k, v in headers.items() if k.lower() == 'x-sismulnet-device-id'), '')


def public_key(admin, device_id):
    body = admin.request('GET', f'/devices/{device_id}')[2]
    key = body.split('Public key</dt><dd class="col-sm-8"><code class="text-break">')[1].split('<')[0]
    return html.unescape(key)  # html/template escapes '+' as &#43;


def node_verified():
    result = wsl_root('bash', '/mnt/c/sismul-net/scripts/node/verify-node.sh')
    return result.returncode == 0, [line for line in result.stdout.splitlines() if line.startswith('FAIL')]


def main():
    creds = dict(line.split(': ', 1) for line in open(e2e.CREDENTIALS, encoding='utf-8-sig').read().splitlines() if ': ' in line)
    admin = Browser()
    record('admin signs in', admin.login(creds['email'], creds['password']) == 303)
    stamp = time.strftime('%H%M%S')
    survivor, victim = create(admin, f'Restart survivor {stamp}'), create(admin, f'Revoke while down {stamp}')
    record('two devices active before the restart', bool(wait_state(admin, survivor, 'active')) and bool(wait_state(admin, victim, 'active')))
    survivor_key = public_key(admin, survivor)

    for mode in ('--terminate', '--shutdown'):
        args = ['wsl', '--terminate', 'Ubuntu'] if mode == '--terminate' else ['wsl', '--shutdown']
        subprocess.run(args, check=True, timeout=120)
        time.sleep(3)
        if mode == '--shutdown':
            # Node is down: new desired state must wait, with a visible error, not fail.
            pending = create(admin, f'Created while down {stamp}')
            admin.request('POST', f'/devices/{victim}/revoke', {}, headers={'HX-Request': 'true', 'X-CSRF-Token': admin.csrf()})
            time.sleep(10)
            body = admin.request('GET', f'/devices/{pending}')[2]
            record('device created while node is down waits as pending', 'text-bg-warning">pending<' in body)
            record('pending device shows the node error', 'node observation unavailable' in body or 'Retrying' in body)
            body = admin.request('GET', f'/devices/{victim}')[2]
            record('revocation while node is down waits as revoking', 'text-bg-danger">revoking<' in body)
        ok, tail = launcher()
        record(f'launcher recovers the node after wsl {mode}', ok, ' '.join(tail))
        ok, failures = node_verified()
        record(f'verify-node passes after wsl {mode}', ok, ' '.join(failures))
        record(f'managed peer restored on the node after wsl {mode}', survivor_key in node_keys())

    record('pending device becomes active after recovery', bool(wait_state(admin, pending, 'active', 60)))
    record('revoking device becomes revoked after recovery', bool(wait_state(admin, victim, 'revoked', 60)))
    record('survivor still active', bool(wait_state(admin, survivor, 'active')))

    ok, tail = launcher('-RestartApps')
    record('control plane restart', ok, ' '.join(tail))
    admin = Browser()
    record('admin signs in after control plane restart', admin.login(creds['email'], creds['password']) == 303)
    record('state persisted across control plane restart', bool(wait_state(admin, survivor, 'active')) and bool(wait_state(admin, pending, 'active')))

    # Leave no test peers behind.
    for device in (survivor, pending):
        admin.request('POST', f'/devices/{device}/revoke', {}, headers={'HX-Request': 'true', 'X-CSRF-Token': admin.csrf()})
    record('test devices revoked', bool(wait_state(admin, survivor, 'revoked')) and bool(wait_state(admin, pending, 'revoked')))
    ok, tail = launcher('-CheckOnly')
    record('final launcher check', ok, ' '.join(tail))
    failed = [label for label, ok in e2e.results if not ok]
    print(f'\n{len(e2e.results) - len(failed)}/{len(e2e.results)} checks passed')
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    main()
