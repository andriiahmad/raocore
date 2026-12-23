"""chibi.jpeg (1 piksel seni = 8x8) -> sprite transparan dengan banyak ekspresi."""
import os, sys
from PIL import Image, ImageDraw
OUT = sys.argv[1]; os.makedirs(OUT, exist_ok=True)
src = Image.open("/DATA/Media/chibi.jpeg").convert("RGB")
art = Image.new("RGB", (128, 128))
for y in range(128):
    for x in range(128):
        k = [src.getpixel((x*8+i, y*8+j)) for i in (3,4,5) for j in (3,4,5)]
        art.putpixel((x, y), tuple(sorted(c[n] for c in k)[4] for n in range(3)))

LATAR = art.getpixel((2, 2))
jarak = lambda c: sum(abs(a-b) for a, b in zip(c, LATAR))
tanda = (255, 0, 255)
kerja = art.copy()
for benih in [(0,0),(127,0),(0,127),(127,127),(64,0),(64,127),(0,64),(127,64)]:
    if kerja.getpixel(benih) != tanda:
        ImageDraw.floodfill(kerja, benih, tanda, thresh=18)
rgba = art.convert("RGBA"); halo = Image.new("RGBA", (128,128))
for y in range(128):
    for x in range(128):
        r, g, b = art.getpixel((x, y))
        buang = kerja.getpixel((x, y)) == tanda or jarak((r,g,b)) < 13
        if y < 25 and b - r > 28:            # halo jadi lapisan sendiri
            halo.putpixel((x, y), (r, g, b, 255)); buang = True
        if y < 25 and jarak((r,g,b)) < 45: buang = True
        if y > 110 and b > r and max(r,g,b)-min(r,g,b) < 16 and r < 135: buang = True  # bayangan
        if buang: rgba.putpixel((x, y), (0,0,0,0))

KULIT=(253,234,220,255); GARIS=(62,32,34,255); PUTIH=(255,255,255,255)
BIBIR=(150,74,82,255); LIDAH=(236,140,150,255); PIPI=(255,176,170,255); AIR=(120,205,245,255)
MATA = (54, 73)  # titik tengah mata kiri dan kanan

def titik(d, pts, warna=GARIS):
    d.point(pts, fill=warna)

def mata(d, im, jenis):
    if jenis == "biasa": return
    for i, cx in enumerate(MATA):
        x0 = cx - 5
        if jenis == "kantuk":
            d.rectangle([x0, 50, x0+10, 53], fill=KULIT)
            d.line([(x0+1, 54), (x0+9, 54)], fill=GARIS, width=1)
            continue
        if jenis == "sedih":
            a, b = (49, 47) if i == 0 else (47, 49)   # alis naik di sisi dalam
            d.line([(cx-4, a), (cx+4, b)], fill=GARIS)
            titik(d, [(cx-4 if i == 0 else cx+4, 59), (cx-4 if i == 0 else cx+4, 60)], AIR)
            continue
        d.rectangle([x0, 50, x0+10, 58], fill=KULIT)
        if jenis == "kedip":
            d.line([(cx-3, 55), (cx+3, 55)], fill=GARIS); titik(d, [(cx-4,54),(cx+4,54),(cx-5,54) if i == 0 else (cx+5,54)])
        elif jenis in ("senang", "malu"):
            for dy in (0, 1):
                d.line([(cx-4, 56+dy), (cx-2, 53+dy), (cx+2, 53+dy), (cx+4, 56+dy)], fill=GARIS)
        elif jenis == "pusing":
            u, p = (cx-3, cx+3) if i == 0 else (cx+3, cx-3)
            for dy in (0, 1):
                d.line([(u, 51+dy), (p, 54+dy), (u, 57+dy)], fill=GARIS)
        elif jenis == "kaget":
            d.ellipse([cx-4, 50, cx+4, 58], fill=PUTIH, outline=GARIS)
            d.rectangle([cx-1, 53, cx, 55], fill=GARIS)
    if jenis == "malu":
        for cx in MATA:
            for x in range(cx-4, cx+5, 3):
                d.line([(x, 61), (x+1, 60)], fill=(240,120,130,255))
            d.line([(cx-4, 62), (cx+4, 62)], fill=PIPI)

def mulut(d, jenis, bicara):
    bentuk = {"senang":"lebar","malu":"kecil","sedih":"cemberut","pusing":"gelombang","kaget":"o","kantuk":"kecil"}.get(jenis, "senyum")
    if bicara: bentuk = "buka"
    if bentuk == "senyum": return
    d.rectangle([60, 61, 68, 66], fill=KULIT)
    if bentuk == "buka":
        d.rectangle([62, 62, 65, 65], fill=BIBIR); d.line([(63,65),(64,65)], fill=LIDAH)
    elif bentuk == "lebar":
        d.polygon([(60,61),(67,61),(65,65),(62,65)], fill=BIBIR); d.line([(62,64),(65,64)], fill=LIDAH)
    elif bentuk == "kecil": d.line([(63,63),(64,63)], fill=BIBIR)
    elif bentuk == "cemberut": titik(d, [(62,64),(63,63),(64,63),(65,64)], BIBIR)
    elif bentuk == "gelombang": titik(d, [(60,63),(61,62),(62,63),(63,64),(64,63),(65,62),(66,63),(67,64)], BIBIR)
    elif bentuk == "o": d.ellipse([62,62,65,66], fill=BIBIR)

kotak = Image.alpha_composite(rgba, halo).getbbox()
for jenis in ("biasa","kedip","senang","kantuk","pusing","kaget","sedih","malu"):
    for bicara in (False, True):
        im = rgba.copy(); d = ImageDraw.Draw(im)
        mata(d, im, jenis); mulut(d, jenis, bicara)
        im.crop(kotak).save(f"{OUT}/{jenis}{'-buka' if bicara else ''}.png")
halo.crop(kotak).save(f"{OUT}/halo.png")
print("ukuran sprite:", (kotak[2]-kotak[0], kotak[3]-kotak[1]), "kotak", kotak)

# ---- pose badan dan tambalan wajah untuk maskot yang bergerak ----
POSE = OUT + "/pose"; MUKA = OUT + "/muka"
os.makedirs(POSE, exist_ok=True); os.makedirs(MUKA, exist_ok=True)
dasar = Image.open(f"{OUT}/biasa.png").convert("RGBA")          # 60 x 108
TEPI=(70,68,86,255); BAJU=(168,166,172,255); BAJU_T=(188,186,192,255); KULIT2=(255,220,205,255); TEPI_K=(150,80,80,255)

def angkat_kaki(im, sisi, naik):
    x0, x1 = (15, 30) if sisi == 0 else (30, 45)
    kaki = im.crop((x0, 91, x1, 108))
    im.paste((0,0,0,0), (x0, 91, x1, 108))
    im.alpha_composite(kaki.crop((0, naik, x1-x0, 17)), (x0, 91))

def lengan_naik(im, sisi, tinggi):
    d = ImageDraw.Draw(im)
    x = lambda v: v if sisi == 0 else 59 - v
    bahu, siku, tangan = (x(17), 68), (x(9), 61 - tinggi // 2), (x(5), 50 - tinggi)
    d.line([bahu, siku, tangan], fill=TEPI, width=9, joint="curve")
    d.line([bahu, siku, tangan], fill=BAJU, width=7, joint="curve")
    d.line([siku, tangan], fill=BAJU_T, width=3)
    d.ellipse([tangan[0]-4, tangan[1]-6, tangan[0]+4, tangan[1]+2], fill=KULIT2, outline=TEPI_K)

def tanpa_tangan(im):
    for x0, x1 in ((6, 18), (42, 55)):
        for y in range(79, 91):
            for x in range(x0, x1):
                r, g, b, a = im.getpixel((x, y))
                if a and r > 80 and r - b > 14: im.putpixel((x, y), (0,0,0,0))

def pose(nama, kaki=None, lengan=None):
    im = dasar.copy(); im.paste((0,0,0,0), (15, 0, 46, 13))   # sisa titik halo
    if kaki is not None: angkat_kaki(im, kaki, 3)
    if lengan:
        tanpa_tangan(im)
        for sisi, t in enumerate(lengan): lengan_naik(im, sisi, t)
    im.save(f"{POSE}/{nama}.png")

pose("diri"); pose("jalan1", kaki=0); pose("jalan2", kaki=1)
pose("angkat1", kaki=0, lengan=(6, 0)); pose("angkat2", kaki=1, lengan=(0, 6))
KOTAK_MUKA = (14, 40, 46, 58)
for f in os.listdir(OUT):
    if f.endswith(".png") and f != "halo.png":
        Image.open(f"{OUT}/{f}").crop(KOTAK_MUKA).save(f"{MUKA}/{f}")
