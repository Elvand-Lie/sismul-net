"""Unprivileged self-checks: no live networking, sudo or configuration writes."""
import base64
import contextlib
import importlib.machinery
import io
import json
from pathlib import Path
import subprocess
import tempfile
import os
import unittest
from unittest.mock import patch

ctl = importlib.machinery.SourceFileLoader('peerctl', str(Path(__file__).with_name('wg-peerctl'))).load_module()

class PeerctlTest(unittest.TestCase):
    def test_monitoring_installers_require_apply(self):
        for name in ['install-status.sh', 'install-monitoring-ssh.sh']:
            script = str(Path(__file__).with_name(name))
            result = subprocess.run(['bash', script], capture_output=True, text=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn('After approval', result.stderr)

    def test_provision_requires_explicit_apply(self):
        script = str(Path(__file__).with_name('provision.sh'))
        for args in [[], ['--tunnel-only'], ['--apply', '--unknown']]:
            result = subprocess.run(['bash', script, *args], capture_output=True, text=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn('After review and approval', result.stderr)

    def test_key_validation(self):
        self.assertTrue(ctl.valid_key(base64.b64encode(b'x'*32).decode()))
        for key in ['bad', '', base64.b64encode(bytes(32)).decode()]:
            self.assertFalse(ctl.valid_key(key))
    def test_status_no_secrets(self):
        def output(*args):
            field = args[-1]
            return {'public-key':'PUBLIC', 'listen-port':'51820', 'show':'[{"ifname":"wg0","flags":["UP"]}]', 'peers':'PEER', 'latest-handshakes':'PEER 123', 'transfer':'PEER 20 30', 'allowed-ips':'PEER 10.8.1.2/32'}[field]
        with patch.object(ctl, 'run', side_effect=output) as calls, patch.object(ctl.subprocess, 'run') as service:
            service.return_value.returncode = 0
            out=io.StringIO()
            with contextlib.redirect_stdout(out): ctl.status()
            value=json.loads(out.getvalue())
            self.assertTrue(value['interface_up'])
            self.assertEqual(value['peers'][0]['receive_bytes'],20)
            self.assertNotIn('private',out.getvalue())
            self.assertFalse(any('dump' in c.args or 'showconf' in c.args for c in calls.call_args_list))
    def test_add_persistence_and_collisions(self):
        key = base64.b64encode(b'x'*32).decode()
        other = base64.b64encode(b'y'*32).decode()
        real_open = open
        with tempfile.TemporaryDirectory() as directory:
            config = Path(directory)/'wg0.conf'
            config.write_text('# SismulNet managed\n[Interface]\nPrivateKey = secret\n')
            def mapped_open(path, *args, **kwargs):
                if str(path) == '/run/lock/sismulnet.lock': path = Path(directory)/'lock'
                return real_open(path, *args, **kwargs)
            with patch.object(ctl, 'Path', return_value=config), patch('builtins.open', side_effect=mapped_open), patch.object(ctl, 'run', return_value='stripped'), patch.object(ctl.subprocess, 'run'):
                with contextlib.redirect_stdout(io.StringIO()):
                    ctl.add(key, '10.8.1.2')
                    ctl.add(key, '10.8.1.2')
                self.assertEqual(config.read_text().count('[Peer]'), 1)
                self.assertEqual(os.stat(config).st_mode & 0o777, 0o600)
                with self.assertRaises(ValueError): ctl.add(other, '10.8.1.2')
                with self.assertRaises(ValueError): ctl.add(key, '10.8.1.3')
                with self.assertRaises(ValueError): ctl.add(other, '10.8.1.1')

    def test_missing_interface(self):
        with patch.object(ctl, 'run', return_value='[]'), patch.object(ctl.subprocess,'run') as service:
            service.return_value.returncode=3
            out=io.StringIO()
            with contextlib.redirect_stdout(out): ctl.status()
            self.assertFalse(json.loads(out.getvalue())['interface_up'])

    def test_failed_read_is_not_reported_as_down(self):
        with patch.object(ctl, 'run', side_effect=[
            '[{"ifname":"wg0","flags":["UP"]}]',
            subprocess.CalledProcessError(1, ['wg']),
        ]), patch.object(ctl.subprocess, 'run'):
            out = io.StringIO()
            with contextlib.redirect_stdout(out), self.assertRaises(subprocess.CalledProcessError):
                ctl.status()
            self.assertEqual(out.getvalue(), '')

if __name__ == '__main__': unittest.main()
