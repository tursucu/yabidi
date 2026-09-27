#!/usr/bin/env python3
"""Mağaza ve web görsellerini Apple Vision OCR'ıyla denetler (ios/scripts/appstore-ocr.swift).

Kullanım: appstore-check.py [png ya da klasör ...]   (verilmezse design/appstore ve web/src/assets/screens)

Dil yoldan anlaşılır: .../tr/... Türkçe; .../en-US/, .../en-CA/, .../en/... İngilizce.
HATA (çıkış kodu 1):
- tr görselinde "$", "USD" ya da "CA$"
- en görselinde "₺", "TL", "TRY", "CA$" ya da "US$" (Kanada'da da tutar "$" yazılır: -AppleLocale en_CA)
- Premium'a ait özellik gösteren mağaza görüntüsünde (appstore-captions.json › shots[].premium) "Premium" rozeti yok
  (kural 2.3.2)
UYARI (başarısız saymaz; --strict ile sayar):
- en görselinde Türkçe arayüz kelimesi ya da Türkçe harf (ç ğ ı ö ş ü İ)
- tr görselinde İngilizce arayüz kelimesi
Örnek verideki kişi, marka ve hesap adları (Garanti Bonus, Starbucks, Yapı Kredi World…) uyarı sayılmaz.
"""
import json
import os
import re
import subprocess
import sys
import unicodedata

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
OCR = os.path.join(HERE, "appstore-ocr.swift")
CAPTIONS = os.path.join(HERE, "appstore-captions.json")
DEFAULT_PATHS = [os.path.join(ROOT, "design", "appstore"), os.path.join(ROOT, "web", "src", "assets", "screens")]

# Arayüz kelimeleri (katlanmış: küçük harf, Türkçe harfler Latin karşılığıyla; OCR "Ö"yü "O" okuyabiliyor).
TURKISH_UI = [
    "ozet", "hareketler", "asistan", "planlar", "hesaplar", "butce", "butcesi", "butcen", "hedefler", "borclar",
    "gelir", "gider", "kalan", "tumu", "yaklasan", "bugun", "dun", "net deger", "varliklar", "duzenle", "onayla",
    "vazgec", "bildir", "para ekle", "kartopu", "toplam", "asistana yaz", "yapay zeka", "gun", "ayda", "bu ay",
    "eylul", "ekim", "harcadin", "kaydedeyim",
]
ENGLISH_UI = [
    "summary", "transactions", "assistant", "plans", "accounts", "budget", "goals", "debts", "income", "expense",
    "left", "days", "today", "yesterday", "see all", "edit", "confirm", "cancel", "report", "open report",
    "add money", "avalanche", "snowball", "net worth", "assets", "upcoming", "this month", "september",
    "october", "message the assistant", "talking to ai", "save this", "payoff", "total debt", "total saved",
    "categories", "spending", "a month", "debt-free", "estimate",
]
TURKISH_LETTERS = set("çğıöşüÇĞİÖŞÜ")


def fold(text):
    table = str.maketrans({"ı": "i", "İ": "i", "I": "i"})
    text = text.translate(table).lower()
    return "".join(c for c in unicodedata.normalize("NFD", text) if unicodedata.category(c) != "Mn")


def words_in(text, vocabulary):
    folded = fold(text)
    return [w for w in vocabulary if re.search(r"(?<![a-z0-9])" + re.escape(w) + r"(?![a-z0-9])", folded)]


def language_of(path):
    parts = os.path.normpath(path).split(os.sep)
    if "tr" in parts:
        return "tr"
    if any(p in ("en", "en-US", "en-CA") for p in parts):
        return "en"
    return None


def premium_shots():
    """Premium rozeti taşıması gereken mağaza görüntülerinin adları (appstore-captions.json › shots[].premium)."""
    with open(CAPTIONS, encoding="utf-8") as f:
        return {shot["file"] for shot in json.load(f)["shots"] if shot.get("premium")}


PREMIUM = premium_shots()


def needs_premium_badge(path):
    """Mağaza görüntüsü (design/appstore/…) ve Premium'a ait bir özellik gösteriyor mu."""
    parts = os.path.normpath(os.path.abspath(path)).split(os.sep)
    in_store = any(a == "design" and b == "appstore" for a, b in zip(parts, parts[1:]))
    return in_store and os.path.splitext(parts[-1])[0] in PREMIUM


def collect(paths):
    files = []
    for path in paths:
        if os.path.isdir(path):
            for folder, _, names in os.walk(path):
                files += [os.path.join(folder, n) for n in sorted(names) if n.endswith(".png")]
        elif path.endswith(".png"):
            files.append(path)
    return sorted(f for f in files if language_of(f))


def ocr(files):
    result = subprocess.run(["swift", OCR, *files], capture_output=True, text=True)
    if result.returncode != 0:
        sys.exit("OCR başarısız:\n" + result.stderr)
    return [json.loads(line) for line in result.stdout.splitlines() if line.strip()]


def check(page):
    language = language_of(page["file"])
    errors, warnings = [], []
    for line in page["lines"]:
        text = line["text"]
        where = f"y={int(line['box'][1])}"
        if language == "tr":
            for token in ("CA$", "$"):
                if token in text:
                    errors.append(f"'{token}' in \"{text}\" ({where})")
                    break
            if re.search(r"\bUSD\b", text):
                errors.append(f"'USD' in \"{text}\" ({where})")
            for word in words_in(text, ENGLISH_UI):
                warnings.append(f"İngilizce '{word}' in \"{text}\" ({where})")
        else:
            if "₺" in text:
                errors.append(f"'₺' in \"{text}\" ({where})")
            for token in ("TL", "TRY"):
                if re.search(r"(?<![A-Za-z])" + token + r"(?![A-Za-z])", text):
                    errors.append(f"'{token}' in \"{text}\" ({where})")
            for token in ("CA$", "US$"):
                if token in text:
                    errors.append(f"'{token}' in \"{text}\" ({where})")
            letters = sorted(set(text) & TURKISH_LETTERS)
            if letters:
                warnings.append(f"Türkçe harf {''.join(letters)} in \"{text}\" ({where})")
            for word in words_in(text, TURKISH_UI):
                warnings.append(f"Türkçe '{word}' in \"{text}\" ({where})")
    if needs_premium_badge(page["file"]) and not any(re.search(r"\bPremium\b", l["text"]) for l in page["lines"]):
        errors.append("Premium rozeti yok (appstore-captions.json › shots[].premium, kural 2.3.2)")
    return errors, warnings


def main():
    args = sys.argv[1:]
    strict = "--strict" in args
    paths = [a for a in args if a != "--strict"] or DEFAULT_PATHS
    files = collect(paths)
    if not files:
        sys.exit("denetlenecek görsel yok: " + " ".join(paths))
    failed = flagged = 0
    for page in ocr(files):
        errors, warnings = check(page)
        path = os.path.abspath(page["file"])
        name = os.path.relpath(path, ROOT) if path.startswith(ROOT + os.sep) else page["file"]
        if errors or warnings:
            print(f"{'HATA ' if errors else 'uyarı'} {name}")
            for e in errors:
                print(f"    HATA  {e}")
            for w in warnings:
                print(f"    uyarı {w}")
        failed += bool(errors)
        flagged += bool(warnings)
    print(f"{len(files)} görsel denetlendi: {failed} hatalı, {flagged} uyarılı.")
    sys.exit(1 if failed or (strict and flagged) else 0)


if __name__ == "__main__":
    main()
