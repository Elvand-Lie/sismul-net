"""Live end-to-end test of the running control plane against the real WSL node.

Run on the Windows control-plane host after the node upgrade was approved:

    python scripts/live-e2e.py

It signs in as the admin (credentials file outside the repository), creates two
throwaway user accounts, and as one of them issues a full-tunnel device through the
web form. The one-time configuration goes straight to a root-only directory in WSL
for scripts/node/client-test.sh; it is never printed or written to Windows disk.
It then checks real traffic, isolation, revocation, drift removal, ownership,
deactivation and the audit log. Test accounts are deactivated, not deleted.
"""
import html
import http.cookiejar
import json
import os
import re
import secrets
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

BASE = 'http://127.0.0.1:8081'
NODE = 'local-1'
CREDENTIALS = os.path.join(os.environ['LOCALAPPDATA'], 'SismulNet', 'control-plane', 'admin-credentials.txt')
CLIENT_TEST = '/mnt/c/sismul-net/scripts/node/client-test.sh'
results = []
BADGES = {'pending': 'warning', 'active': 'success', 'revoking': 'danger', 'revoked': 'secondary'}


def record(label, ok, detail=''):
    results.append((label, ok))
    print(('PASS ' if ok else 'FAIL ') + label + (f' ({detail})' if detail else ''), flush=True)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class Browser:
    """One cookie jar, like one browser profile. Redirects are not followed."""

    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect)

    def request(self, method, path, form=None, headers=None):
        data = urllib.parse.urlencode(form).encode() if form is not None else None
        req = urllib.request.Request(BASE + path, data=data, method=method, headers=headers or {})
        if data is not None:
            req.add_header('Content-Type', 'application/x-www-form-urlencoded')
        try:
            with self.opener.open(req, timeout=20) as r:
                return r.status, dict(r.headers), r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, dict(e.headers), e.read().decode()

    def login(self, email, password):
        return self.request('POST', '/login', {'email': email, 'password': password})[0]

    def csrf(self):
        body = self.request('GET', '/')[2]
        return re.search(r'name="csrf-token" content="([^"]+)"', body).group(1)


def wsl_root(*args, stdin=None):
    # Bytes, not text mode: Windows text mode would turn LF into CRLF on stdin.
    result = subprocess.run(['wsl', '-d', 'Ubuntu', '-u', 'root', '--exec', *args],
                            input=stdin.encode() if stdin is not None else None, capture_output=True, timeout=120)
    result.stdout = result.stdout.decode(errors='replace')
    return result


def wait_state(browser, device_id, wanted, seconds=40):
    deadline = time.time() + seconds
    while time.time() < deadline:
        body = browser.request('GET', f'/devices/{device_id}/status', headers={'HX-Request': 'true'})[2]
        # The status badge, not the lifecycle stepper (which lists every state).
        if f'badge text-bg-{BADGES[wanted]}">{wanted}<' in body:
            return body
        time.sleep(1)
    return ''


def main():
    creds = dict(line.split(': ', 1) for line in open(CREDENTIALS, encoding='utf-8-sig').read().splitlines() if ': ' in line)
    admin = Browser()
    status, headers, _ = admin.request('GET', '/')
    record('anonymous dashboard redirects to login', status == 303 and headers.get('Location') == '/login')
    record('wrong admin password rejected', Browser().login(creds['email'], 'not-the-password') == 401)
    record('admin signs in', admin.login(creds['email'], creds['password']) == 303)
    token = admin.csrf()

    # Two throwaway accounts with random passwords that exist only in this process.
    stamp = time.strftime('%Y%m%d%H%M%S')
    accounts = {}
    for name in ('owner', 'other'):
        email, password = f'e2e-{name}-{stamp}@sismulnet.local', secrets.token_urlsafe(18)
        code = admin.request('POST', '/admin/users', {'email': email, 'name': f'E2E {name}', 'password': password, 'role': 'user', 'csrf': token})[0]
        record(f'admin creates {name} account', code == 303)
        accounts[name] = (email, password)
    owner, other = Browser(), Browser()
    record('owner signs in', owner.login(*accounts['owner']) == 303)
    record('other user signs in', other.login(*accounts['other']) == 303)
    record('user cannot open admin pages', owner.request('GET', '/admin')[0] == 403)

    # Full-tunnel device through the real web form.
    status, headers, body = owner.request('POST', '/devices', {'name': f'E2E laptop {stamp}', 'kind': 'laptop', 'region': NODE, 'tunnel': 'full', 'csrf': owner.csrf()})
    device_id = next((v for k, v in headers.items() if k.lower() == 'x-sismulnet-device-id'), '')
    config = html.unescape(re.search(r'(?s)<textarea[^>]*>(.*?)</textarea>', body).group(1)) if status == 200 else ''
    record('device created with one-time config', status == 200 and device_id.isdigit() and 'PrivateKey = ' in config)
    record('create response is not cacheable', headers.get('Cache-Control') == 'no-store')
    record('QR code delivered in the response', 'src="data:image/png;base64,' in body)
    record('config is full tunnel with DNS', 'AllowedIPs = 0.0.0.0/0, ::/0' in config and 'DNS = ' in config)
    record('reconciler confirms peer on the real node', bool(wait_state(owner, device_id, 'active')))
    detail = owner.request('GET', f'/devices/{device_id}')[2]
    private_line = config.splitlines()[1]
    record('config cannot be retrieved again', private_line not in detail and '<textarea' not in detail)
    record('other user cannot see the device', other.request('GET', f'/devices/{device_id}')[0] == 404)

    # Real traffic from an isolated client namespace on the node host.
    wsl_root(CLIENT_TEST, 'teardown')
    put = wsl_root('bash', '-c', 'umask 077; install -d -m 700 /run/sismulnet-client-test && cat > /run/sismulnet-client-test/client.conf', stdin=config)
    config = private_line = None  # drop the private key from this process
    setup = wsl_root(CLIENT_TEST, 'setup', '/run/sismulnet-client-test/client.conf')
    record('client namespace set up from web config', put.returncode == 0 and setup.returncode == 0, setup.stdout.strip())
    check = wsl_root(CLIENT_TEST, 'check')
    print(check.stdout, end='')
    record('all client checks passed (traffic, DNS, NAT, isolation, IPv6)', check.returncode == 0 and 'FAIL' not in check.stdout and 'PASS' in check.stdout)
    time.sleep(6)
    body = owner.request('GET', f'/devices/{device_id}')[2]
    record('dashboard shows recent activity', 'active recently' in body)
    record('dashboard shows transfer counters', re.search(r'received [1-9][0-9.]* [KMG]?i?B', body) is not None)

    # Revoke through HTMX; the real peer must disappear and the client lose access.
    revoke = owner.request('POST', f'/devices/{device_id}/revoke', {}, headers={'HX-Request': 'true', 'X-CSRF-Token': owner.csrf()})
    record('revoke records revoking first', revoke[0] == 200 and 'text-bg-danger">revoking<' in revoke[2])
    record('reconciler confirms removal (revoked)', bool(wait_state(owner, device_id, 'revoked')))
    after = wsl_root(CLIENT_TEST, 'check')
    record('revoked client can no longer reach the gateway', 'FAIL ping VPN gateway' in after.stdout)
    record('revoked client can no longer reach the Internet', 'FAIL HTTPS to the Internet through tunnel' in after.stdout)
    teardown = wsl_root(CLIENT_TEST, 'teardown')
    record('client namespace and secrets removed', teardown.returncode == 0)

    # Drift: a throwaway runtime peer appears, and only an explicit admin request removes it.
    stray = wsl_root('bash', '-c', 'k=$(wg genkey | wg pubkey); wg set wg0 peer "$k" allowed-ips 10.8.1.250/32 && echo "$k"').stdout.strip()
    deadline, page = time.time() + 30, ''
    while time.time() < deadline and stray not in page:
        time.sleep(2)
        page = admin.request('GET', '/admin')[2]
    record('unmanaged peer reported as drift', f'value="{stray}"' in page)
    management = '5h1qDgI18WL1/B9332U7jla5LpHlO4lPx8LKQcik+lM='
    record('management peer shown as protected (no remove action)', f'name="public_key" value="{management}"' not in page)
    for key in (stray, management):
        admin.request('POST', f'/admin/nodes/{NODE}/drift', {'public_key': key, 'csrf': token})
    deadline = time.time() + 40
    peers = ''
    while time.time() < deadline:
        peers = wsl_root('wg', 'show', 'wg0', 'peers').stdout
        page = admin.request('GET', '/admin')[2]
        if stray not in peers and '>refused<' in page:
            break
        time.sleep(2)
    record('requested drift peer removed by reconciler', stray not in peers)
    record('management peer refused and kept', management in peers and '>refused<' in page)

    # Deactivation ends the session; the audit log has the trail.
    users = admin.request('GET', '/admin/users')[2]
    for name in ('owner', 'other'):
        user_id = re.search(r'action="/admin/users/(\d+)/active"[^<]*<input[^>]*>\s*<input type="hidden" name="active" value="false">', users.split(accounts[name][0])[1]).group(1)
        admin.request('POST', f'/admin/users/{user_id}/active', {'active': 'false', 'csrf': token})
    record('deactivated user is signed out', owner.request('GET', '/')[0] == 303)
    record('deactivated user cannot sign in', Browser().login(*accounts['owner']) == 401)
    audit = admin.request('GET', '/admin/audit')[2]
    for event in ('user_created', 'login', 'pending', 'active', 'revoking', 'revoked', 'drift_removal_requested', 'drift_removed', 'drift_removal_refused', 'user_deactivated'):
        record(f'audit log contains {event}', f'>{event}<' in audit)

    failed = [label for label, ok in results if not ok]
    print(f'\n{len(results) - len(failed)}/{len(results)} checks passed')
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    main()
