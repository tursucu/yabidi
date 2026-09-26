#!/usr/bin/env python3
"""İki ekran görüntüsü setini karşılaştırır.
Kullanım: python3 ios/scripts/snapdiff.py <önce> <sonra> [<fark çıktısı>]
Her görüntü için farklı piksel oranını yazar; eşik üstündekiler için kırmızı işaretli fark görüntüsü kaydeder.
"""
import sys, os
from PIL import Image, ImageChops

before, after = sys.argv[1], sys.argv[2]
out = sys.argv[3] if len(sys.argv) > 3 else os.path.join(after, "_diff")
TOLERANCE = 12          # kanal başına küçük renk farkları (bulanık cam, yumuşatma) sayılmaz
LIMIT = 0.0005          # piksellerin %0,05'inden fazlası farklıysa "değişti"
changed = 0
names = sorted(n for n in os.listdir(before) if n.endswith(".png"))
for name in names:
    a_path, b_path = os.path.join(before, name), os.path.join(after, name)
    if not os.path.exists(b_path):
        print(f"YOK      {name}"); changed += 1; continue
    a, b = Image.open(a_path).convert("RGB"), Image.open(b_path).convert("RGB")
    if a.size != b.size:
        print(f"BOYUT    {name} {a.size} → {b.size}"); changed += 1; continue
    diff = ImageChops.difference(a, b).convert("L").point(lambda v: 255 if v > TOLERANCE else 0)
    ratio = sum(1 for v in diff.getdata() if v) / (a.width * a.height)
    if ratio > LIMIT:
        changed += 1
        os.makedirs(out, exist_ok=True)
        marked = b.copy()
        marked.paste((255, 0, 0), mask=diff)
        marked.resize((b.width // 3, b.height // 3)).save(os.path.join(out, name.replace(".png", ".jpg")), quality=80)
        print(f"FARKLI   {name}  %{ratio*100:.2f}")
    else:
        print(f"aynı     {name}")
print(f"\n{len(names)} görüntü, {changed} farklı")
sys.exit(1 if changed else 0)
