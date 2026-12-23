import { useCallback, useEffect, useImperativeHandle, useLayoutEffect, useRef, useState } from "react";
import Mesin, { LANTAI } from "./mesin.js";
import { UCAPAN, DIANGKAT, DIKOCOK, TIDUR, TIDUR_SANTAI, TRANSFER, acak } from "./suasana.js";

const WAJAH = ["biasa", "kedip", "senang", "kantuk", "pusing", "kaget", "sedih", "malu"];
// Tampak samping memakai wajah asli gambarnya; yang ditambahkan cuma kedip.
function namaGambar(pose, wajah, buka) {
  if (pose === "tidur" || pose.startsWith("panjat")) return pose;
  if (pose.startsWith("digantung")) return pose;
  if (pose.startsWith("kanan") || pose.startsWith("kiri")) return `${pose}_${wajah === "kedip" ? "kedip" : "biasa"}`;
  return `${pose}_${wajah}${buka ? "_b" : ""}`;
}

const SEMUA = ["tidur", "panjat1", "panjat2",
  "digantung1", "digantung2",
  ...["diri", "angkat1", "angkat2", "kanan0", "kanan1", "kanan2", "kanan3", "kiri0", "kiri1", "kiri2", "kiri3"]
    .flatMap(p => WAJAH.flatMap(w => [namaGambar(p, w, false), namaGambar(p, w, true)]))];
const IKON = { hati: "♥", bintang: "✦", nada: "♪", zzz: "z", seru: "!", debu: "●" };
const skala = () => 1;
const ganggu = () => dispatchEvent(new Event("rao-ganggu"));

function bacaDunia() {
  return {
    lebar: document.documentElement.clientWidth,
    tinggi: innerHeight,
    pijakan: Array.from(document.querySelectorAll("[data-pijak]"), el => {
      const r = el.getBoundingClientRect();
      return { id: el.dataset.pijak, kiri: r.left + 8, kanan: r.right - 8, atas: r.top };
    }),
  };
}

// Unduh semua gambar di awal supaya pergantian pose tidak berkedip.
for (const n of new Set(SEMUA)) new Image().src = `rao/${n}.png`;

export default function Maskot({ ref, s, dasar, tidur, kalem, transfer, tenang }) {
  const [gambar, setGambar] = useState("diri_biasa");
  const [ucapan, setUcapan] = useState("");
  const [efek, setEfek] = useState([]);
  const elGambar = useRef(null), elBadan = useRef(null), elBalon = useRef(null), elBayang = useRef(null);
  const mesin = useRef(null);
  const reaksiKini = useRef(null);        // { eks, sampai }
  const bicara = useRef({ teks: "", mulai: 0, sampai: 0 });
  const pegangan = useRef(null);
  const gendong = useRef({ teks: "", ganti: 0, goyang: 0, arah: 0 });
  const ukuranBalon = useRef([0, 0]);
  const injak = useRef({});
  const nomor = useRef(0);
  const jam = useRef(new Set());
  const props = useRef({});
  const beruntun = useRef({ waktu: 0, kali: 0 });
  props.current = { s, dasar, tidur, kalem, transfer, tenang };

  const nanti = useCallback((fn, ms) => {
    const t = setTimeout(() => { jam.current.delete(t); fn(); }, ms);
    jam.current.add(t);
  }, []);

  const tabur = useCallback((jenis, x, y, jumlah = 1) => {
    const baru = Array.from({ length: jumlah }, (_, i) => ({
      id: ++nomor.current, jenis,
      x: x + (i ? (Math.random() - 0.5) * 80 : 0),
      y: y + (i ? (Math.random() - 0.5) * 40 : 0),
    }));
    setEfek(e => [...e.slice(-40), ...baru]);
    nanti(() => setEfek(e => e.filter(p => !baru.includes(p))), 1400);
  }, [nanti]);

  // Titik di tubuh Rao (u, v dalam piksel seni) sebagai koordinat layar.
  const titik = useCallback((u, v) => {
    const m = mesin.current;
    return [m.x + (u - 32) * m.s, m.y - (108 - v) * m.s];
  }, []);

  const reaksi = useCallback((eks, teks, lama = 2200) => {
    const kini = performance.now();
    reaksiKini.current = eks ? { eks, sampai: kini + lama } : null;
    if (teks) bicara.current = { teks, mulai: kini, sampai: kini + Math.max(lama, teks.length * 35 + 1200) };
  }, []);

  const lompat = useCallback(() => {
    const m = mesin.current;
    if (m.pijak) m.lompatKe(m.x, m.y, m.pijak.id);
  }, []);

  useImperativeHandle(ref, () => ({
    // Klik kartu: Rao mendatanginya lalu berkomentar.
    datangi(id, teks) {
      if (props.current.tidur) return;
      const m = mesin.current, p = bacaDunia().pijakan.find(p => p.id === id);
      reaksi("biasa", teks, 3500);
      if (!p || !m.pijak) return;
      if (p.atas > m.tinggiBadan * 0.75 && p.atas < innerHeight - 40 && m.pijak.id !== id)
        m.lompatKe((p.kiri + p.kanan) / 2, p.atas, id);
    },
  }), [reaksi]);

  // Ketukan menurut bagian tubuh.
  function ketuk(u, v) {
    const kini = performance.now(), b = beruntun.current;
    b.kali = kini - b.waktu < 1500 ? b.kali + 1 : 1;
    b.waktu = kini;
    const di = titik(u, v), m = mesin.current;
    if (props.current.dasar === TIDUR) { tabur("seru", ...titik(46, 16)); return reaksi("kantuk", "Hmm... masih malam...", 2600); }
    if (props.current.dasar === TIDUR_SANTAI) return reaksi(null, "Zzz... hmm...", 1800);
    if (v < 11) { tabur("bintang", ...di, 7); return reaksi("kaget", acak(UCAPAN.halo)); }
    if (v < 29 && (u < 21 || u > 43)) { tabur("seru", ...di); return reaksi(b.kali > 2 ? "malu" : "kaget", acak(UCAPAN.telinga)); }
    if (v < 62) {
      tabur("hati", ...di, 3);
      return b.kali > 5 ? reaksi("malu", UCAPAN.geli[0], 2600) : reaksi("senang", acak(UCAPAN.kepala));
    }
    tabur("bintang", ...di, 3);
    reaksi("senang", acak(UCAPAN.badan), 1500);
    lompat();
  }

  // Ukuran balon hanya diukur saat isinya berubah.
  useLayoutEffect(() => { ukuranBalon.current = [elBalon.current.offsetWidth, elBalon.current.offsetHeight]; }, [ucapan]);

  // Satu putaran animasi: gerakkan mesin, lalu tulis ke layar hanya yang berubah.
  useEffect(() => {
    const m = (mesin.current ||= new Mesin(skala(), bacaDunia()));
    let frame, lalu = performance.now(), kedipBerikut = lalu + 2500, ambien = 0;
    let dunia = bacaDunia(), umurDunia = 0;
    const tulisan = new Map();
    const tulis = (el, isi) => { if (tulisan.get(el) !== isi) { tulisan.set(el, isi); el.style.cssText = isi; } };
    const basi = () => { umurDunia = 0; };

    function putar(kini) {
      const dt = Math.min(0.033, (kini - lalu) / 1000);
      lalu = kini;
      const P = props.current;
      if (kini > umurDunia) { dunia = bacaDunia(); umurDunia = kini + 500; }
      m.s = skala();
      m.tidur = P.tidur;
      m.bebas = !P.tenang && !matchMedia("(prefers-reduced-motion: reduce)").matches;
      if (P.tidur && m.keadaan === "diam") m.ganti("tidur");

      const kejadian = m.langkah(dt, dunia);
      if (kejadian === "keras") { reaksi("pusing", "Aduh! Pelan-pelan...", 1800); tabur("bintang", ...titik(32, 16), 6); }
      if (kejadian === "mendarat") { tabur("debu", m.x - 16 * m.s, m.y - 6); tabur("debu", m.x + 16 * m.s, m.y - 6); }
      if (kejadian === "panjat" && Math.random() < 0.5) reaksi(null, "Hup, manjat!", 1800);
      if (kejadian === "sampai") reaksi("senang", "Sampai juga!", 1600);

      // Selama digendong ucapannya berganti, juga saat ditahan diam.
      const G = gendong.current;
      if (m.keadaan === "pegang" && kini > G.ganti) {
        G.teks = acak(DIANGKAT.filter(d => d !== G.teks));
        G.ganti = kini + 2600;
        reaksi(null, G.teks, 2400);
      }

      const kartu = m.pijak && m.pijak.id !== LANTAI ? dunia.pijakan.find(k => k.id === m.pijak.id) : null;
      if (kartu && injak.current.id === kartu.id && Math.abs(kartu.atas - injak.current.atas) > 8) ganggu();
      injak.current = { id: kartu?.id, atas: kartu?.atas };

      const { pose, dy, sudut } = m.rupa();
      const g = m.gepeng, rebah = pose === "tidur";
      tulis(elBadan.current, `width:${64 * m.s}px;height:${108 * m.s}px;transform:translate(${Math.round(m.x - 32 * m.s)}px,${Math.round(m.y - 108 * m.s + dy)}px) rotate(${Math.round(sudut)}deg) scale(${(1 + g * 0.6).toFixed(2)},${(1 - g).toFixed(2)})`);
      // Sprite tidur lebih lebar dan pendek daripada yang berdiri.
      const [lw, lh] = rebah ? [102, 70] : [64, 108];
      tulis(elGambar.current, `width:${lw * m.s}px;height:${lh * m.s}px`);
      const diTanah = !!m.pijak && m.keadaan !== "duduk";
      tulis(elBayang.current, `width:${(rebah ? 80 : 32) * m.s}px;height:${3 * m.s}px;opacity:${diTanah ? 1 : 0};transform:translate(${Math.round(m.x - (rebah ? 40 : 16) * m.s)}px,${Math.round(m.y - 2 * m.s)}px)`);
      elBadan.current.classList.toggle("rebah", rebah);
      elBadan.current.classList.toggle("digantung", m.keadaan === "pegang");

      // Wajah: reaksi > keadaan gerak > suasana hati. Kedip menimpa mata terbuka.
      if (kini > kedipBerikut + 140) kedipBerikut = kini + 1800 + Math.random() * 3200;
      const r = reaksiKini.current && kini < reaksiKini.current.sampai ? reaksiKini.current.eks : null;
      const gerak = { pegang: "kaget", jatuh: "kaget", lompat: "senang", lari: "senang", pusing: "pusing", tidur: "kedip" }[m.keadaan];
      let eks = r ?? gerak ?? P.dasar.eks;
      if (kini > kedipBerikut && ["biasa", "sedih", "kantuk"].includes(eks)) eks = "kedip";

      const o = bicara.current;
      const huruf = Math.floor((kini - o.mulai) / 35);
      const teks = kini < o.sampai ? o.teks.slice(0, huruf) : "";
      const buka = kini < o.sampai && huruf < o.teks.length && huruf % 4 < 2;
      setGambar(namaGambar(pose, eks, buka));
      setUcapan(teks);
      const [w, h] = ukuranBalon.current;
      let x = m.x - w / 2, y = m.y - (rebah ? 70 : 108) * m.s - h - 4;
      if (y < 8) {   // tidak muat di atas kepala: taruh di samping
        y = Math.max(8, m.y - 92 * m.s);
        x = m.x + 30 * m.s + w < dunia.lebar ? m.x + 30 * m.s : m.x - 30 * m.s - w;
      }
      x = Math.max(8, Math.min(dunia.lebar - w - 8, x));
      tulis(elBalon.current, `visibility:${teks ? "visible" : "hidden"};transform:translate(${Math.round(x)}px,${Math.round(y)}px)`);

      if (kini > ambien) {
        ambien = kini + 1800;
        if (rebah) tabur("zzz", ...titik(20, 50));
        else if (m.keadaan === "lari") tabur("debu", m.x - m.arah * 18 * m.s, m.y - 6);
        else if (P.dasar.eks === "pusing") tabur("bintang", ...titik(20 + Math.random() * 24, 14));
        else if (m.keadaan === "duduk" && Math.random() < 0.4) tabur("nada", ...titik(52, 40));
      }
      frame = requestAnimationFrame(putar);
    }
    frame = requestAnimationFrame(putar);
    addEventListener("resize", basi);
    addEventListener("scroll", basi, { passive: true });
    return () => { cancelAnimationFrame(frame); removeEventListener("resize", basi); removeEventListener("scroll", basi); };
  }, [reaksi, tabur, titik]);

  useEffect(() => () => jam.current.forEach(clearTimeout), []);

  // Klik dua kali di mana saja memanggil Rao ke titik itu.
  useEffect(() => {
    const dobel = e => {
      if (props.current.tidur || e.target.closest("button, a, .maskot")) return;
      mesin.current.keTitik(bacaDunia(), e.clientX, e.clientY);
      reaksi("senang", "Ke sana!", 1500);
    };
    addEventListener("dblclick", dobel);
    return () => { removeEventListener("dblclick", dobel); };
  }, [reaksi]);

  // Upload/download baru mulai: Rao berkomentar.
  useEffect(() => {
    if (transfer && !props.current.tidur && mesin.current?.keadaan !== "pegang") reaksi("senang", acak(TRANSFER[transfer]), 4000);
  }, [transfer, tidur, reaksi]);

  // Ucapan suasana hati, sesekali diulang atau diselingi celoteh.
  useEffect(() => {
    if (mesin.current?.keadaan !== "pegang" && !props.current.transfer) reaksi(null, dasar === TIDUR_SANTAI ? acak(UCAPAN.santai) : dasar.ucap(props.current.s), 4500);
    const t = setInterval(() => {
      if (tidur || pegangan.current || props.current.transfer) return;
      const P = props.current;
      const kalimat = P.kalem && Math.random() < 0.6 ? acak(UCAPAN.iseng) : dasar.ucap(P.s);
      reaksi(null, kalimat, 4000);
    }, 16000);
    return () => clearInterval(t);
  }, [dasar, tidur, reaksi]);

  function turun(e) {
    e.preventDefault();
    e.currentTarget.setPointerCapture(e.pointerId);
    const m = mesin.current;
    pegangan.current = { x: e.clientX, y: e.clientY, gx: m.x - e.clientX, gy: m.y - e.clientY, angkat: false, t: e.timeStamp };
  }
  function geser(e) {
    const p = pegangan.current;
    if (!p) return;
    const m = mesin.current;
    if (!p.angkat) {
      if (Math.hypot(e.clientX - p.x, e.clientY - p.y) < 8) return;
      p.angkat = true; m.pegang(); ganggu();
      p.gx = 0; p.gy = 102 * m.s;   // jambul (32, 6 pada sprite) menempel di kursor
      gendong.current.goyang = 0;
      gendong.current.ganti = 0;   // langsung bersuara
    }
    // Dikocok bolak-balik beberapa kali: pusing.
    const G = gendong.current, arah = Math.abs(m.vx) > 500 ? Math.sign(m.vx) : 0;
    if (arah && arah !== G.arah) { G.arah = arah; G.goyang += 1; }
    if (G.goyang > 5) { G.goyang = 0; G.ganti = performance.now() + 2500; reaksi(null, acak(DIKOCOK), 2000); }
    m.seret(e.clientX + p.gx, e.clientY + p.gy, (e.timeStamp - p.t) / 1000);
    p.t = e.timeStamp;
  }
  function naik(e) {
    const p = pegangan.current;
    pegangan.current = null;
    if (!p) return;
    if (p.angkat) {
      const m = mesin.current;
      if (e.timeStamp - p.t > 80) m.vx = m.vy = 0;   // diam dulu sebelum dilepas = tidak dilempar
      m.lepas(); ganggu();
    } else {
      const m = mesin.current;
      ketuk(32 + (e.clientX - m.x) / m.s, 108 - (m.y - e.clientY) / m.s);
    }
  }

  return (
    <div className="lapisan-maskot">
      <div ref={elBayang} className="bayang" />
      <div
        ref={elBadan} className="maskot" role="button" tabIndex={0} aria-label="Rao: ketuk, atau seret untuk mengangkat"
        onPointerDown={turun} onPointerMove={geser} onPointerUp={naik} onPointerCancel={naik}
        onKeyDown={e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); ketuk(32, 40); } }}
      >
        <img ref={elGambar} src={`rao/${gambar}.png`} alt="" draggable="false" className="sprite" />
      </div>
      <p ref={elBalon} className="balon" role="status">{ucapan}</p>
      {efek.map(p => (
        <span key={p.id} className={`efek ${p.jenis}`} style={{ left: p.x, top: p.y }} aria-hidden="true">{IKON[p.jenis]}</span>
      ))}
    </div>
  );
}
