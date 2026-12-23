"""Pakai gambar asli di grid pikselnya (1 piksel seni = 8x8). Hanya latar yang dibuang.
Argumen: folder keluaran, folder hasil sprite.py (ekspresi tampak depan)."""
import os, sys
from PIL import Image, ImageDraw
OUT, DEPAN = sys.argv[1], sys.argv[2]; os.makedirs(OUT, exist_ok=True)
K = 8; W, H, ATAS = 64, 108, 9                       # kanvas, dan baris teratas pada grid 128

def seni(nama):
    src = Image.open(f"/DATA/Media/{nama}.jpeg").convert("RGB")
    w, h = src.width // K, src.height // K
    art = Image.new("RGB", (w, h))
    for y in range(h):
        for x in range(w):
            px = [src.getpixel((x*K+i, y*K+j)) for i in (3,4,5) for j in (3,4,5)]
            art.putpixel((x, y), tuple(sorted(c[n] for c in px)[4] for n in range(3)))
    return art

def potong(nama, bayang):
    art = seni(nama); w, h = art.size
    latar = art.getpixel((2, 2)); tanda = (255, 0, 255); kerja = art.copy()
    for benih in [(0,0),(w-1,0),(0,h-1),(w-1,h-1),(w//2,0),(w//2,h-1),(0,h//2),(w-1,h//2)]:
        if kerja.getpixel(benih) != tanda: ImageDraw.floodfill(kerja, benih, tanda, thresh=18)
    out = art.convert("RGBA")
    for y in range(h):
        for x in range(w):
            r, g, b = art.getpixel((x, y))
            jarak = abs(r-latar[0]) + abs(g-latar[1]) + abs(b-latar[2])
            buang = kerja.getpixel((x, y)) == tanda or jarak < 13
            if y < 25 and jarak < 45 and b - r <= 28: buang = True
            if y > bayang and b > r and max(r,g,b)-min(r,g,b) < 16 and 78 < r < 120: buang = True
            if buang: out.putpixel((x, y), (0,0,0,0))
    return out

def simpan(im, nama): im.save(f"{OUT}/{nama}.png")

def geser_kaki(im, batas, kolom, dx, angkat):
    """Pindahkan piksel satu kaki (milik gambar asli) tanpa menggambar baru."""
    x0, x1 = kolom
    kaki = im.crop((x0, batas, x1, H))
    im.paste((0,0,0,0), (x0, batas, x1, H))
    return kaki, (x0 + dx, batas - angkat)

def melangkah(dasar, batas, dekat, jauh, hadap, langkah):
    if langkah == 0: return dasar.copy()
    gerak = {1: ((3, 1), (-2, 0)), 2: ((0, 0), (0, 2)), 3: ((-2, 0), (3, 1))}[langkah]
    im = dasar.copy()
    potongan = [geser_kaki(im, batas, kolom, dx * hadap, a) for kolom, (dx, a) in zip((dekat, jauh), gerak)]
    lapis = Image.new("RGBA", (W, H))
    for kaki, posisi in (potongan[1], potongan[0]): lapis.alpha_composite(kaki, posisi)
    lapis.alpha_composite(im)                        # rok tetap di depan pangkal kaki
    return lapis

# ---- depan: ekspresi dari sprite.py, halo disatukan ----
halo = Image.open(f"{DEPAN}/halo.png").convert("RGBA")
for jenis in ("biasa","kedip","senang","kantuk","pusing","kaget","sedih","malu"):
    for akhir_lama, akhir in (("", ""), ("-buka", "_b")):
        muka = Image.open(f"{DEPAN}/{jenis}{akhir_lama}.png").convert("RGBA"); muka.alpha_composite(halo)
        im = Image.new("RGBA", (W, H)); im.paste(muka, (2, 0))
        simpan(im, f"diri_{jenis}{akhir}")
        for n, (x0, x1) in enumerate(((21, 32), (32, 43)), 1):   # diangkat: kaki berayun
            a = im.copy(); kaki, pos = geser_kaki(a, 92, (x0, x1), 0, 3); a.alpha_composite(kaki, pos)
            simpan(a, f"angkat{n}_{jenis}{akhir}")

# ---- samping: mata berkedip saja, langkah dari kaki aslinya ----
KULIT, BULU = (253,233,218,255), (62,32,34,255)
for arah, gambar, kiri_potong, mata_x, hadap, dekat, jauh in (
        ("kanan", "kanan2", 34, 67, 1, (23, 32), (32, 41)),
        ("kiri",  "kiri2",  32, 55, -1, (30, 40), (22, 30))):
    dasar = potong(gambar, 110).crop((kiri_potong, ATAS, kiri_potong + W, ATAS + H))
    for jenis in ("biasa", "kedip"):
        muka = dasar.copy()
        if jenis == "kedip":
            x = mata_x - kiri_potong; y = 51 - ATAS; d = ImageDraw.Draw(muka)
            d.rectangle([x, y, x+7, y+8], fill=KULIT); d.line([(x+1, y+6), (x+6, y+6)], fill=BULU)
        for langkah in range(4):
            simpan(melangkah(muka, 91, dekat, jauh, hadap, langkah), f"{arah}{langkah}_{jenis}")

# ---- belakang: untuk memanjat ----
blk = potong("belakang2", 110).crop((32, ATAS, 32 + W, ATAS + H))
for n, kolom in enumerate(((20, 32), (32, 44)), 1):
    a = blk.copy(); kaki, pos = geser_kaki(a, 92, kolom, 0, 4); a.alpha_composite(kaki, pos)
    simpan(a, f"panjat{n}")

t = potong("tidur2", 75); t = t.crop(t.getbbox()); simpan(t, "tidur")
print("sprite:", len(os.listdir(OUT)), "| tidur", t.size)

# ---- digantung kursor: gambar mouse.jpeg ----
m = seni("mouse"); d = potong("mouse", 200)
for y in range(0, 26):
    for x in range(40, 90):
        r, g, b = m.getpixel((x, y))
        kursor = 58 <= x <= 73 and (y <= 14 or (y <= 18 and (min(r,g,b) > 228 or max(r,g,b) < 55)))
        if kursor or b - r > 28: d.putpixel((x, y), (0,0,0,0))    # halo lama ikut dibuang
for y in range(112, 128):                                          # bayangan di bawah kaki
    for x in range(128): d.putpixel((x, y), (0,0,0,0))
badan = d.crop((32, ATAS, 32 + W, ATAS + H))
# halo utuh (yang di gambar ini tertutup kursor) diambil dari tampak depan, di belakang jambul
gantung = Image.new("RGBA", (W, H)); gantung.paste(halo, (2, 1)); gantung.alpha_composite(badan)
simpan(gantung, "digantung1")
# frame kedua: kaki dicerminkan supaya terlihat meronta
b2 = gantung.copy(); kaki = b2.crop((19, 90, 45, H)).transpose(Image.FLIP_LEFT_RIGHT)
b2.paste(kaki, (19, 90)); simpan(b2, "digantung2")
