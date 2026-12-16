#!/usr/bin/env python3
"""Testes do pacote offline da Troca segura: conteúdo, política, determinismo e adulteração.
A procedência (atestado do GitHub) é gerada pelo workflow share-bundle.yml e só dá para conferir
numa execução real dele. Rode: python3 scripts/test_share_bundle.py"""
import hashlib, os, re, shutil, sys, tempfile, unittest, zipfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import share_bundle as sb


def read(p):
    with open(p, "rb") as f:
        return f.read()


class Bundle(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d, True)
        self.z = sb.build(os.path.join(self.d, "out"), "9.9.9")

    def test_contents_and_sums(self):
        with zipfile.ZipFile(self.z) as z:
            names = sorted(z.namelist())
            self.assertEqual(names, sorted(f"{sb.FOLDER}/{n}" for n in ["LEIA-ME.txt", "SHA256SUMS", "icon.png", "share-crypto.js", "share-kdf.js", "share.html", "share.js"]))
            lines = [l for l in z.read(f"{sb.FOLDER}/SHA256SUMS").decode().split("\n") if l]
            self.assertEqual(len(lines), 5)
            for line in lines:
                h, f = line.split("  ")
                self.assertEqual(h, hashlib.sha256(z.read(f"{sb.FOLDER}/{f}")).hexdigest(), f)
                if f != "share.html":  # o HTML é ajustado para abrir offline (ver offline_html)
                    self.assertEqual(z.read(f"{sb.FOLDER}/{f}"), read(os.path.join(sb.DOCS, f)))
            readme = z.read(f"{sb.FOLDER}/LEIA-ME.txt").decode()
            self.assertIn("9.9.9", readme)
            self.assertIn("gh attestation verify", readme)
            self.assertIn("share-bundle.yml", readme)

    def test_page_has_no_network_and_same_policy(self):
        with zipfile.ZipFile(self.z) as z:
            html = z.read(f"{sb.FOLDER}/share.html").decode()
        self.assertIn("connect-src 'none'", html)
        self.assertNotIn('src="http', html)
        for bad in ("integrity=", "crossorigin=", "<script>", 'rel="manifest"', "apple-touch-icon"):
            self.assertNotIn(bad, html)
        csp = lambda h: re.search(r'Content-Security-Policy" content="([^"]+)"', h).group(1)
        self.assertEqual(csp(html), csp(read(os.path.join(sb.DOCS, "share.html")).decode()), "a política CSP não pode mudar")

    def test_reproducible(self):
        z2 = sb.build(os.path.join(self.d, "out2"), "9.9.9")
        self.assertEqual(read(self.z), read(z2))

    def test_changed_file_breaks_sums(self):
        # quem altera um script do pacote não bate mais com o SHA256SUMS
        with zipfile.ZipFile(self.z) as z:
            sums = z.read(f"{sb.FOLDER}/SHA256SUMS").decode()
            tampered = z.read(f"{sb.FOLDER}/share.js") + b"\n// fetch('https://evil.example')\n"
        want = dict(reversed(l.split("  ")) for l in sums.split("\n") if l)["share.js"]
        self.assertNotEqual(want, hashlib.sha256(tampered).hexdigest())

    def test_stale_sri_is_refused(self):
        # se share.js mudou e o SRI do HTML não foi recalculado, o pacote não é gerado
        tmp = os.path.join(self.d, "docs")
        os.makedirs(tmp)
        for f in sb.FILES:
            shutil.copy(os.path.join(sb.DOCS, f), tmp)
        with open(os.path.join(tmp, "share.js"), "a") as f:
            f.write("\n//x\n")
        old, sb.DOCS = sb.DOCS, tmp
        try:
            with self.assertRaises(SystemExit):
                sb.build(os.path.join(self.d, "o3"), "9.9.9")
        finally:
            sb.DOCS = old


if __name__ == "__main__":
    unittest.main(verbosity=1)
