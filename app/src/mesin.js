// Mesin gerak Rao. JavaScript murni, tanpa React, supaya bisa diuji sendiri.
// Koordinat layar: (x, y) = titik tengah telapak kaki.
// dunia = { lebar, tinggi, pijakan: [{ id, kiri, kanan, atas }] }; lantai = dunia.tinggi.
export const G = 1300;
export const LANTAI = "lantai";
const acak = (a, b) => a + Math.random() * (b - a);
const jepit = (v, a, b) => Math.max(a, Math.min(b, v));

export default class Mesin {
  constructor(s, dunia) {
    this.s = s;                                   // piksel layar per piksel seni
    this.x = dunia.lebar * 0.7; this.y = -20; this.vx = 0; this.vy = 0;
    this.keadaan = "jatuh"; this.pijak = null; this.t = 0; this.waktu = 0;
    this.tujuan = null; this.arah = 1; this.gepeng = 0; this.bebas = true; this.tidur = false;
  }

  get tinggiBadan() { return 108 * this.s; }
  get setengah() { return 24 * this.s; }

  cari(dunia, id) {
    if (id === LANTAI) return { id, kiri: 0, kanan: dunia.lebar, atas: dunia.tinggi };
    return dunia.pijakan.find(p => p.id === id);
  }

  // Pijakan yang bisa didatangi: cukup rendah supaya kepala tidak hilang di atas layar.
  terjangkau(dunia) {
    return dunia.pijakan.filter(p => p.atas > this.tinggiBadan * 0.9 && p.atas < dunia.tinggi - 40 && p.kanan - p.kiri > 60);
  }

  ganti(keadaan, t = 0) { this.keadaan = keadaan; this.t = t; }

  diam(t = acak(3, 8)) { this.vx = this.vy = 0; this.tujuan = null; this.ganti("diam", t); }

  jalanKe(x, lari = false, lalu = null) {
    const p = this.pijak; if (!p) return;
    this.tujuan = { x, lalu };
    this.arah = x >= this.x ? 1 : -1;
    this.ganti(lari ? "lari" : "jalan");
  }

  // Lompatan balistik menuju titik (x, y).
  lompatKe(x, y, id) {
    const puncak = Math.max(40, Math.min(this.y, y) - 70);
    const naik = Math.sqrt(2 * Math.max(10, this.y - puncak) / G);
    const turun = Math.sqrt(2 * Math.max(10, y - puncak) / G);
    this.vy = -G * naik;
    this.vx = (x - this.x) / (naik + turun);
    if (Math.abs(this.vx) > 1) this.arah = Math.sign(this.vx);
    this.tujuan = { id }; this.pijak = null;
    this.ganti("lompat");
  }

  // Jalan ke sisi kartu lalu panjat sampai ke atasnya. Hanya dari lantai.
  panjatKe(dunia, p) {
    const kiri = Math.abs(this.x - p.kiri) < Math.abs(this.x - p.kanan);
    const x = jepit(kiri ? p.kiri : p.kanan, this.setengah, dunia.lebar - this.setengah);
    this.jalanKe(x, false, { panjat: p.id, arah: kiri ? 1 : -1 });
  }

  panjatDinding(dunia) {
    const kiri = this.x < dunia.lebar / 2;
    this.jalanKe(kiri ? this.setengah : dunia.lebar - this.setengah, false,
      { dinding: kiri ? -1 : 1, sampai: acak(this.tinggiBadan, dunia.tinggi * 0.6) });
  }

  keTitik(dunia, x, y) {
    if (this.keadaan === "pegang") return;
    // Ada pijakan di dekat titik itu? Lompat ke sana. Kalau tidak, lari.
    const p = this.terjangkau(dunia).find(p => x > p.kiri && x < p.kanan && Math.abs(y - p.atas) < 90);
    if (p && this.pijak?.id !== p.id) return this.lompatKe(x, p.atas, p.id);
    if (!this.pijak) return;
    const kini = this.cari(dunia, this.pijak.id);
    if (kini && x > kini.kiri && x < kini.kanan) return this.jalanKe(x, true);
    this.lompatKe(x, dunia.tinggi, LANTAI);
  }

  pegang() { this.pijak = null; this.tujuan = null; this.vx = this.vy = 0; this.ganti("pegang"); }

  seret(x, y, dt) {
    if (dt > 0) { this.vx = this.vx * 0.5 + ((x - this.x) / dt) * 0.5; this.vy = this.vy * 0.5 + ((y - this.y) / dt) * 0.5; }
    this.x = x; this.y = y;
  }

  lepas() { this.vx = jepit(this.vx, -1500, 1500); this.vy = jepit(this.vy, -1500, 1500); this.ganti("jatuh"); }

  // Pilih kegiatan berikutnya saat menganggur.
  pilihAksi(dunia) {
    if (this.tidur) return this.ganti("tidur");
    if (!this.bebas) return this.diam(3);
    const p = this.cari(dunia, this.pijak.id);
    const kartu = this.terjangkau(dunia).filter(k => k.id !== this.pijak.id);
    const r = Math.random();
    const xAcak = () => acak(Math.max(p.kiri, this.setengah) + 4, Math.min(p.kanan, dunia.lebar - this.setengah) - 4);
    if (r < 0.34) return this.jalanKe(xAcak());
    if (r < 0.39) return this.jalanKe(xAcak(), true);
    if (r < 0.55 && kartu.length) {
      const k = kartu[Math.floor(Math.random() * kartu.length)];
      if (this.pijak.id === LANTAI && Math.random() < 0.6) return this.panjatKe(dunia, k);
      return this.lompatKe(acak(k.kiri + 30, k.kanan - 30), k.atas, k.id);
    }
    if (r < 0.61 && this.pijak.id === LANTAI) return this.panjatDinding(dunia);
    if (r < 0.88 && this.pijak.id !== LANTAI) return this.ganti("duduk", acak(7, 15));
    if (r < 0.91 && this.pijak.id !== LANTAI) return this.lompatKe(xAcak(), dunia.tinggi, LANTAI);
    return this.diam();
  }

  mendarat(p, laju) {
    this.y = p.atas; this.pijak = { id: p.id, kiri: p.kiri }; this.vx = this.vy = 0;
    this.gepeng = jepit(laju / 2600, 0.08, 0.35);
    if (laju > 1500) { this.ganti("pusing", 1.6); return "keras"; }
    this.diam(acak(2, 4));
    return "mendarat";
  }

  // Majukan dt detik. Mengembalikan nama kejadian (atau null).
  langkah(dt, dunia) {
    this.waktu += dt;
    this.gepeng = Math.max(0, this.gepeng - dt * 1.6);
    const k = this.keadaan;
    if (k === "pegang") return null;

    // Ikuti pijakan kalau halaman digulir; jatuh kalau pijakannya hilang.
    if (this.pijak && k !== "panjat") {
      const p = this.cari(dunia, this.pijak.id);
      const hilang = !p || (p.id !== LANTAI && p.atas < this.tinggiBadan * 0.85) || p.atas > dunia.tinggi + 1;
      if (!hilang) { this.x += p.kiri - this.pijak.kiri; this.pijak.kiri = p.kiri; this.y = p.atas; }
      if (hilang || this.x < p.kiri - 4 || this.x > p.kanan + 4) { this.pijak = null; this.ganti("jatuh"); return "jatuh"; }
    }

    if (this.keadaan === "diam") { this.t -= dt; if (this.t <= 0) this.pilihAksi(dunia); }
    else if (this.keadaan === "duduk" || this.keadaan === "pusing") { this.t -= dt; if (this.t <= 0) this.diam(); }
    else if (this.keadaan === "tidur") { if (!this.tidur) this.diam(); }
    else if (this.keadaan === "jalan" || this.keadaan === "lari") {
      const v = (this.keadaan === "lari" ? 90 : 34) * this.s;
      const sisa = this.tujuan.x - this.x;
      this.vx = Math.sign(sisa) * v;
      if (Math.abs(sisa) <= v * dt) {
        this.x = this.tujuan.x;
        const lalu = this.tujuan.lalu;
        if (!lalu) this.diam();
        else {
          this.tujuan = lalu; this.vx = 0; this.pijak = null; this.ganti("panjat");
          return "panjat";
        }
      } else this.x += this.vx * dt;
    } else if (this.keadaan === "panjat") {
      const j = this.tujuan;
      const p = j.panjat ? this.cari(dunia, j.panjat) : null;
      if (j.panjat && !p) { this.ganti("jatuh"); return "jatuh"; }
      const batas = p ? p.atas : j.sampai;
      this.y -= 30 * this.s * dt;
      if (this.y <= batas) {
        if (p) { this.x = jepit(this.x + j.arah * this.setengah, p.kiri + 8, p.kanan - 8); this.mendarat(p, 0); return "sampai"; }
        const kartu = this.terjangkau(dunia);
        const t = kartu[Math.floor(Math.random() * kartu.length)];
        if (t) this.lompatKe(acak(t.kiri + 30, t.kanan - 30), t.atas, t.id);
        else this.lompatKe(dunia.lebar / 2, dunia.tinggi, LANTAI);
        return "lompat";
      }
    } else if (this.keadaan === "lompat" || this.keadaan === "jatuh") {
      const sebelum = this.y;
      this.vy += G * dt; this.x += this.vx * dt; this.y += this.vy * dt;
      // Mantul di dinding layar.
      if (this.x < this.setengah || this.x > dunia.lebar - this.setengah) {
        this.x = jepit(this.x, this.setengah, dunia.lebar - this.setengah);
        this.vx *= -0.55;
      }
      if (this.y - this.tinggiBadan < -200) this.vy = Math.max(this.vy, 0);
      if (this.vy > 0) {
        const incar = this.keadaan === "lompat" && this.tujuan?.id;
        const calon = dunia.pijakan.filter(p => (!incar || p.id === incar) && p.atas > this.tinggiBadan * 0.9 &&
          this.x >= p.kiri && this.x <= p.kanan && sebelum <= p.atas + 2 && this.y >= p.atas);
        if (calon.length) return this.mendarat(calon.sort((a, b) => a.atas - b.atas)[0], this.vy);
        if (this.y >= dunia.tinggi) return this.mendarat(this.cari(dunia, LANTAI), this.vy);
      }
    }
    return null;
  }

  // Tampilan untuk frame ini: pose badan, geser, dan kemiringan.
  rupa() {
    const k = this.keadaan, w = this.waktu, s = this.s;
    const giliran = (laju, daftar) => daftar[Math.floor(w * laju) % daftar.length];
    const sisi = this.arah > 0 ? "kanan" : "kiri";
    let pose = "diri", dy = 0, sudut = 0;
    if (k === "jalan") pose = sisi + giliran(6, [1, 2, 3, 0]);
    else if (k === "lari") { pose = sisi + giliran(11, [1, 2, 3, 0]); sudut = this.arah * 5; }
    else if (k === "panjat") pose = giliran(2.5, ["panjat1", "panjat2"]);
    else if (k === "pegang") { pose = giliran(6, ["digantung1", "digantung2"]); sudut = jepit(-this.vx / 40, -28, 28) + Math.sin(w * 7) * 5; }
    else if (k === "lompat" || k === "jatuh") {
      if (Math.abs(this.vx) > 60) pose = sisi + 1;
      else pose = this.vy < 0 ? "angkat1" : "angkat2";
      sudut = jepit(this.vx / 60, -14, 14);
    }
    else if (k === "duduk") dy = 17 * s;
    else if (k === "tidur") pose = "tidur";
    else if (k === "pusing") sudut = Math.sin(w * 9) * 6;
    return { pose, dy, sudut };
  }
}
