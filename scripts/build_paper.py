#!/usr/bin/env python3
"""Builds the printable technical analysis (papers/*.html and, if Chrome is found, papers/*.pdf).

Usage: python3 scripts/build_paper.py [--no-pdf]
The text lives in scripts/analysis_content.py (the same source as the guide's "Análise técnica" tab).
Anyone can regenerate the PDFs with Google Chrome/Chromium installed; the HTML files are self-contained.
"""
import os, shutil, subprocess, sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
import analysis_render as ar

out = os.path.normpath(os.path.join(here, "..", "papers"))
os.makedirs(out, exist_ok=True)
names = {"pt": "ferrolho-analise-tecnica.pt", "en": "ferrolho-technical-analysis.en"}
for lang, base in names.items():
    path = os.path.join(out, base + ".html")
    open(path, "w", encoding="utf-8").write(ar.paper(lang))
    print("wrote", os.path.relpath(path))

if "--no-pdf" in sys.argv:
    sys.exit(0)
chrome = next((c for c in (os.environ.get("CHROME"), shutil.which("google-chrome"), shutil.which("chromium"), shutil.which("chromium-browser"),
                           "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
                           r"C:\Program Files\Google\Chrome\Application\chrome.exe") if c and os.path.exists(c)), None)
if not chrome:
    print("Chrome/Chromium não encontrado: HTML gerado, PDF ignorado (defina CHROME=/caminho). / Chrome not found: PDF skipped.")
    sys.exit(0)
for base in names.values():
    src = os.path.join(out, base + ".html")
    dst = os.path.join(out, base + ".pdf")
    subprocess.run([chrome, "--headless=new", "--disable-gpu", "--no-pdf-header-footer", "--print-to-pdf=" + dst, "file://" + src],
                   check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    print("wrote", os.path.relpath(dst), os.path.getsize(dst) // 1024, "KB")
