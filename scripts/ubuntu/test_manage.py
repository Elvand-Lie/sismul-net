"""Offline manager tests: temporary files and fake wg commands only."""
import base64
import importlib.machinery
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

manager = importlib.machinery.SourceFileLoader('manager', str(Path(__file__).with_name('wg-manage'))).load_module()

def key(value): return base64.b64encode(bytes([value])*32).decode()

class ManagerTest(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        root = Path(self.directory.name)
        self.config = root/'wg0.conf'; self.manifest = root/'owners.json'
        self.original = '# SismulNet managed\n[Interface]\nPrivateKey = fixture-only\nAddress = 10.8.1.1/24\n\n[Peer]\nPublicKey = '+key(2)+'\nAllowedIPs = 10.8.1.2/32\n'
        self.config.write_text(self.original);self.manifest.write_text('{}')
        self.runtime = {key(2): '10.8.1.2/32', key(8): '10.8.1.80/32'}
        self.fail_command = False
        for name, value in [('CONFIG',self.config),('MANIFEST',self.manifest),('LOCK',root/'lock')]:
            p=patch.object(manager,name,value);p.start();self.addCleanup(p.stop)
        p=patch.object(manager,'command',side_effect=self.command);p.start();self.addCleanup(p.stop)
    def command(self,*args):
        if args==('show','wg0','public-key'): return key(1)
        if args==('show','wg0','allowed-ips'): return '\n'.join(k+'\t'+v for k,v in self.runtime.items())
        if args[:3]==('set','wg0','peer'):
            if self.fail_command: raise subprocess.CalledProcessError(1,['wg'])
            if args[-1]=='remove': self.runtime.pop(args[3],None)
            else: self.runtime[args[3]]=args[-1]
            return ''
        self.fail('Unexpected command')
    def request(self,operation='add',public=None,address='10.8.1.3'):
        return {'operation':operation,'public_key':public or key(3),'address':address}
    def test_add_remove_preserves_baseline_and_runtime_only_drift(self):
        manager.manage(self.request());manager.manage(self.request())
        self.assertEqual(self.config.read_text().count(key(3)),1)
        self.assertTrue(self.config.read_text().startswith(self.original))
        self.assertEqual(self.config.stat().st_mode & 0o777,0o600)
        manager.manage(self.request('remove'));manager.manage(self.request('remove'))
        self.assertEqual(self.config.read_text(),self.original)
        self.assertEqual(self.runtime,{key(2):'10.8.1.2/32',key(8):'10.8.1.80/32'})
    def test_unmanaged_and_protected_operations_denied(self):
        for request in [self.request(public=key(2)),self.request('remove',key(8),'10.8.1.80'),self.request(address='10.8.1.2'),self.request(public=key(1)),self.request(address='10.8.1.80')]:
            with self.assertRaises(manager.Rejected): manager.manage(request)
        self.assertEqual(self.config.read_text(),self.original)
    def test_interrupted_apply_retry_and_pending_revoke(self):
        manager.manage(self.request('remove'))
        self.fail_command=True
        with self.assertRaises(subprocess.CalledProcessError): manager.manage(self.request())
        self.assertEqual(json.loads(self.manifest.read_text())[key(3)],'10.8.1.3')
        self.fail_command=False;manager.manage(self.request());manager.manage(self.request('remove'))
        self.assertNotIn(key(3),self.runtime)
    def test_invalid_json_values(self):
        for request in [{},self.request(address='10.8.1.3; id'),self.request(public='invalid'),dict(self.request(),extra='x')]:
            with self.assertRaises(manager.Rejected): manager.manage(request)

if __name__=='__main__': unittest.main()
